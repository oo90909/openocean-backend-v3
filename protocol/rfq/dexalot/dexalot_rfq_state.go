package dexalot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"time"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type pair struct {
	Base          string `json:"base"`
	Quote         string `json:"quote"`
	LiquidityUSD  string `json:"liquidityUSD"`
	BaseAddress   string `json:"baseAddress"`
	QuoteAddress  string `json:"quoteAddress"`
	BaseDecimals  int    `json:"baseDecimals"`
	QuoteDecimals int    `json:"quoteDecimals"`
}

type pairs map[string]pair

type price struct {
	Bids [][]*big.Float `json:"bids"`
	Asks [][]*big.Float `json:"asks"`
}

type prices map[string]price

type priceRoot struct {
	Prices prices `json:"prices"`
}

type signReq struct {
	ChainID     string         `json:"chainid"`
	TakerAsset  common.Address `json:"takerAsset"`
	MakerAsset  common.Address `json:"makerAsset"`
	TakerAmount string         `json:"takerAmount"`
	UserAddress common.Address `json:"userAddress"`
	Executor    common.Address `json:"executor"`
}

type signRfq struct {
	Order struct {
		NonceAndMeta string `json:"nonceAndMeta"`
		Expiry       int    `json:"expiry"`
		MakerAsset   string `json:"makerAsset"`
		TakerAsset   string `json:"takerAsset"`
		Maker        string `json:"maker"`
		Taker        string `json:"taker"`
		MakerAmount  string `json:"makerAmount"`
		TakerAmount  string `json:"takerAmount"`
	} `json:"order"`
	Signature string `json:"signature"`
	Tx        struct {
		To       string `json:"to"`
		Data     string `json:"data"`
		Value    string `json:"value"`
		GasLimit int    `json:"gasLimit"`
	} `json:"tx"`
}

type dexalotClient struct {
	c      *http.Client
	apiUrl *url.URL
	apiKey string
}

func (cc *dexalotClient) pairs(chainId chain.ChainId) (*pairs, error) {
	u := cc.apiUrl.JoinPath("api", "rfq", "pairs")
	q := u.Query()
	q.Set("chainid", chainId.String())
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("x-apikey", cc.apiKey)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var p pairs
	err = json.Unmarshal(data, &p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (cc *dexalotClient) prices(chainId chain.ChainId) (*priceRoot, error) {
	u := cc.apiUrl.JoinPath("api", "rfq", "prices")
	q := u.Query()
	q.Set("chainid", chainId.String())
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("x-apikey", cc.apiKey)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var p priceRoot
	err = json.Unmarshal(data, &p)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (cc *dexalotClient) sign(request *signReq) (*signRfq, error) {
	u := cc.apiUrl.JoinPath("api", "rfq", "firm")
	data, _ := json.Marshal(request)
	req, _ := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(data))
	req.Header.Set("x-apikey", cc.apiKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err = io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var q signRfq
	err = json.Unmarshal(data, &q)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

type orderbook struct {
	Orderbook [][]*big.Float `json:"o"`
	Side      bool           `json:"s"`
}

type dexalotRfqState struct {
	Orderbooks map[string]orderbook `json:"orderbooks"`
	Timestamp  time.Time            `json:"ts"`
}

func (s *dexalotRfqState) compute(from, to token.Token, input *big.Int) *big.Int {
	pair := fmt.Sprintf("%s%s%s", dexalotRfqToken(from), constants.PairSep, dexalotRfqToken(to))
	side := s.Orderbooks[pair].Side
	orderbook := s.Orderbooks[pair].Orderbook

	output := big.NewInt(0)
	if side {
		amounts := []*big.Int{input, constants.BigZero}
		output = calculateOrderPrice(from, to, amounts, orderbook, side)
	} else {
		amounts := []*big.Int{constants.BigZero, input}
		output = calculateOrderPrice(to, from, amounts, orderbook, side)
	}

	return output
}

func calculateOrderPrice(base, quote token.Token, amounts []*big.Int, orderbook [][]*big.Float, side bool) *big.Int {
	result := []*big.Int{}

	for _, amt := range amounts {
		if amt.Cmp(big.NewInt(0)) == 0 {
			result = append(result, amt)
			continue
		}

		left := 0
		right := len(orderbook)
		qty := big.NewInt(0)

		for left < right {
			mid := (left + right) / 2
			qty = rfq.Denormalize(orderbook[mid][1], quote.Decimals())

			if side {
				price := rfq.Denormalize(orderbook[mid][0], base.Decimals())
				qty = new(big.Int).Mul(qty, constants.BigPows[base.Decimals()*2])
				qty = new(big.Int).Div(qty, new(big.Int).Mul(price, constants.BigPows[quote.Decimals()]))
			}

			if qty.Cmp(amt) <= 0 {
				left = mid + 1
			} else {
				right = mid
			}
		}

		price := big.NewInt(0)
		amount := big.NewInt(0)

		if amt.Cmp(qty) == 0 {
			price = rfq.Denormalize(orderbook[left][0], base.Decimals())
			amount = amt
		} else if left == 0 {
			price = big.NewInt(0)
		} else if left < len(orderbook) {
			lPrice := rfq.Denormalize(orderbook[left-1][0], base.Decimals())
			rPrice := rfq.Denormalize(orderbook[left][0], base.Decimals())
			lQty := rfq.Denormalize(orderbook[left-1][1], quote.Decimals())
			rQty := rfq.Denormalize(orderbook[left][1], quote.Decimals())

			if side {
				lQty = new(big.Int).Mul(lQty, constants.BigPows[base.Decimals()*2])
				lQty = new(big.Int).Div(lQty, new(big.Int).Mul(lPrice, constants.BigPows[quote.Decimals()]))

				rQty = new(big.Int).Mul(rQty, constants.BigPows[base.Decimals()*2])
				rQty = new(big.Int).Div(rQty, new(big.Int).Mul(rPrice, constants.BigPows[quote.Decimals()]))
			}

			price = new(big.Int).Mul(new(big.Int).Sub(rPrice, lPrice), new(big.Int).Sub(amt, lQty))
			price = new(big.Int).Div(price, new(big.Int).Sub(rQty, lQty))
			price = new(big.Int).Add(lPrice, price)
			amount = amt
		}

		if !side {
			if price.Cmp(big.NewInt(0)) != 0 {
				r := new(big.Int).Mul(amount, constants.BigPows[base.Decimals()*2])
				r = new(big.Int).Div(r, new(big.Int).Mul(price, constants.BigPows[quote.Decimals()]))
				result = append(result, r)
			} else {
				result = append(result, big.NewInt(0))
			}
		} else {
			r := new(big.Int).Mul(price, new(big.Int).Mul(amount, constants.BigPows[quote.Decimals()]))
			r = new(big.Int).Div(r, constants.BigPows[base.Decimals()*2])
			result = append(result, r)
		}
	}

	if side {
		return result[0]
	}
	return result[1]
}

func dexalotRfqToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}
