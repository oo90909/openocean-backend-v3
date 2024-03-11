package swaap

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

type priceLevel struct {
	Level float64 `json:"level"`
	Price float64 `json:"price"`
}

type orderBook struct {
	Bids []priceLevel `json:"bids"`
	Asks []priceLevel `json:"asks"`
}

type orderBooks struct {
	Levels  map[string]orderBook `json:"levels"`
	Success bool                 `json:"success"`
}

type signRequest struct {
	Origin       string  `json:"origin"`
	Sender       string  `json:"sender"`
	Recipient    string  `json:"recipient"`
	Timestamp    int64   `json:"timestamp"`
	OrderType    uint8   `json:"order_type"`
	TokenIn      string  `json:"token_in"`
	TokenOut     string  `json:"token_out"`
	Amount       string  `json:"amount"`
	Tolerance    float64 `json:"tolerance"`
	NetworkID    uint64  `json:"network_id"`
	ReferralFees float64 `json:"referral_fees"`
}

type signRfq struct {
	ID              string  `json:"id"`
	Recipient       string  `json:"recipient"`
	Expiration      uint64  `json:"expiration"`
	Amount          string  `json:"amount"`
	ExpectedPrice   float64 `json:"expected_price"`
	GuaranteedPrice float64 `json:"guaranteed_price"`
	Success         bool    `json:"success"`
	Calldata        string  `json:"calldata"`
	Router          string  `json:"router"`
}

type swaapClient struct {
	c      *http.Client
	apiUrl *url.URL
	apiKey string
}

func (cc *swaapClient) orderbook(chainId chain.ChainId) (*orderBooks, error) {
	u := cc.apiUrl.JoinPath("v1", "rfq", "prices")
	q := u.Query()
	q.Set("network_id", chainId.String())
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("x-api-key", cc.apiKey)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var o orderBooks
	err = json.Unmarshal(data, &o)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (cc *swaapClient) sign(request *signRequest) (*signRfq, error) {
	u := cc.apiUrl.JoinPath("v1", "rfq", "quote")
	data, _ := json.Marshal(request)
	req, _ := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(data))
	req.Header.Set("x-api-key", cc.apiKey)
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

	var s signRfq
	err = json.Unmarshal(data, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

type swaapRfqState struct {
	OrderBook map[string]orderBook `json:"orderBook,omitempty"`
	Timestamp time.Time            `json:"ts"`
}

func (s *swaapRfqState) compute(from, to token.Token, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()
	size := rfq.Normalize(input, from.Decimals())

	levels := make([]priceLevel, 0)
	pair := fmt.Sprintf("%s%s%s", swaapRfqToken(from), constants.PairSep, swaapRfqToken(to))
	orderBook, ok := s.OrderBook[pair]
	if ok {
		levels = orderBook.Bids
	} else {
		pair = fmt.Sprintf("%s%s%s", swaapRfqToken(to), constants.PairSep, swaapRfqToken(from))
		orderBook, ok = s.OrderBook[pair]
		if ok {
			levels = invertPrices(orderBook.Asks)
		}
	}

	return computeLevelsQuote(size, levels, to.Decimals())
}

func swaapRfqToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}

func inversePrice(pl priceLevel) priceLevel {
	return priceLevel{
		Level: pl.Level * pl.Price,
		Price: 1 / pl.Price,
	}
}

func invertPrices(levels []priceLevel) []priceLevel {
	var invertedLevels []priceLevel
	for _, pl := range levels {
		invertedLevels = append(invertedLevels, inversePrice(pl))
	}
	return invertedLevels
}

func computeLevelsQuote(amount *big.Float, levels []priceLevel, decimals uint8) *big.Int {
	size := len(levels)
	if size == 0 || amount.Cmp(big.NewFloat(0)) == 0 {
		return big.NewInt(0)
	}

	i := 0
	output := big.NewFloat(0)
	previousLevel := big.NewFloat(0)
	remaining := new(big.Float).Set(amount)
	enoughLiquidity := false
	for i < size {
		levelDelta := new(big.Float).Sub(big.NewFloat(levels[i].Level), previousLevel)
		if levelDelta.Cmp(remaining) <= 0 {
			output.Add(output, new(big.Float).Mul(levelDelta, big.NewFloat(levels[i].Price)))
			remaining.Sub(remaining, levelDelta)
			previousLevel.Set(big.NewFloat(levels[i].Level))
			i++
		} else {
			output.Add(output, new(big.Float).Mul(remaining, big.NewFloat(levels[i].Price)))
			enoughLiquidity = true
			break
		}
	}
	if enoughLiquidity {
		return rfq.Denormalize(output, decimals)
	}
	return big.NewInt(0) // not enough liquidity
}
