package native

import (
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

type chainInfo struct {
	ChainId   uint   `json:"chainId"`
	Chain     string `json:"chain"`
	Label     string `json:"label"`
	Token     string `json:"token"`
	IsMainnet bool   `json:"isMainnet"`
}

type level [2]float64
type stateLevel [2]*big.Float

type orderBook struct {
	BaseSymbol    string         `json:"base_symbol"`
	BaseAddress   common.Address `json:"base_address"`
	QuoteSymbol   string         `json:"quote_symbol"`
	QuoteAddress  common.Address `json:"quote_address"`
	Levels        []level        `json:"levels"`
	Side          string         `json:"side"`
	MinimumInBase float64        `json:"minimum_in_base"`
}

type signRequest struct {
	Chain       string `json:"chain"`
	TokenIn     string `json:"token_in"`
	TokenOut    string `json:"token_out"`
	AmountWei   string `json:"amount_wei"`
	FromAddress string `json:"from_address"`
}

type sign struct {
	Success               bool       `json:"success"`
	Orders                []order    `json:"orders"`
	WidgetFee             widgetFee2 `json:"widgetFee"`
	WidgetFeeSignature    string     `json:"widgetFeeSignature"`
	Recipient             string     `json:"recipient"`
	Calldata              string     `json:"calldata"`
	AmountIn              string     `json:"amountIn"`
	AmountOut             string     `json:"amountOut"`
	ToWrap                bool       `json:"toWrap"`
	ToUnwrap              bool       `json:"toUnwrap"`
	FallbackSwapDataArray [][]byte   `json:"fallbackSwapDataArray"`
	Source                string     `json:"source"`
	FunctionCall          string     `json:"functionCall"`
	TxRequest             txRequest  `json:"txRequest"`
}

type order struct {
	Pool                       common.Address `json:"pool"`
	Signer                     common.Address `json:"signer"`
	Recipient                  common.Address `json:"recipient"`
	SellerToken                common.Address `json:"sellerToken"`
	BuyerToken                 common.Address `json:"buyerToken"`
	EffectiveSellerTokenAmount string         `json:"effectiveSellerTokenAmount"`
	SellerTokenAmount          string         `json:"sellerTokenAmount"`
	BuyerTokenAmount           string         `json:"buyerTokenAmount"`
	DeadlineTimestamp          *big.Int       `json:"deadlineTimestamp"`
	Nonce                      *big.Int       `json:"nonce"`
	QuoteID                    string         `json:"quoteId"`
	MultiHop                   bool           `json:"multiHop"`
	Signature                  string         `json:"signature"`
	WidgetFee                  widgetFee1     `json:"widgetFee"`
	WidgetFeeSignature         string         `json:"widgetFeeSignature"`
	ExternalSwapCalldata       string         `json:"externalSwapCalldata"`
	AmountOutMinimum           string         `json:"amountOutMinimum"`
}

type widgetFee1 struct {
	Signer       common.Address `json:"signer"`
	FeeRecipient common.Address `json:"feeRecipient"`
	FeeRate      string         `json:"feeRate"`
}

type widgetFee2 struct {
	Signer       common.Address `json:"signer"`
	FeeRecipient common.Address `json:"feeRecipient"`
	FeeRate      *big.Int       `json:"feeRate"`
}

type txRequest struct {
	Target   string `json:"target"`
	Calldata string `json:"calldata"`
	Value    string `json:"value"`
}

type nativeClient struct {
	c      *http.Client
	apiUrl *url.URL
	apiKey string
}

func (cc *nativeClient) chains() (*[]chainInfo, error) {
	u := cc.apiUrl.JoinPath("v1", "chains")
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("apiKey", cc.apiKey)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var chains []chainInfo
	err = json.Unmarshal(data, &chains)
	if err != nil {
		return nil, err
	}
	return &chains, nil
}

func (cc *nativeClient) orderbook(chainId chain.ChainId) ([]orderBook, error) {
	u := cc.apiUrl.JoinPath("v1", "orderbook")
	q := u.Query()
	q.Set("chainId", chainId.String())
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("apiKey", cc.apiKey)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var orderbooks []orderBook
	err = json.Unmarshal(data, &orderbooks)
	if err != nil {
		return nil, err
	}
	return orderbooks, nil
}

func (cc *nativeClient) sign(request *signRequest) (*sign, error) {
	u := cc.apiUrl.JoinPath("v1", "firm-quote")
	q := u.Query()
	q.Set("chain", request.Chain)
	q.Set("token_in", request.TokenIn)
	q.Set("token_out", request.TokenOut)
	q.Set("amount_wei", request.AmountWei)
	q.Set("from_address", request.FromAddress)
	q.Set("source", "openocean")
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("apiKey", cc.apiKey)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var s sign
	err = json.Unmarshal(data, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

type nativeRfqState struct {
	Levels    map[string][]stateLevel `json:"levels,omitempty"`
	Timestamp time.Time               `json:"ts"`
}

func (s *nativeRfqState) compute(from, to token.Token, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()
	pair := fmt.Sprintf("%s%s%s", nativeRfqToken(from), constants.PairSep, nativeRfqToken(to))
	prices := s.Levels[pair]
	size := rfq.Normalize(input, from.Decimals())
	// if size.Cmp(prices[0][0]) < 0 {
	// 	// check the minimum size
	// 	return constants.BigZero
	// }
	amount := big.NewFloat(0)
	for i := range prices {
		q := prices[i][0]
		p := prices[i][1]
		if size.Cmp(q) > 0 {
			amount = amount.Add(amount, new(big.Float).Mul(q, p))
			size = size.Sub(size, q)
		} else {
			amount = amount.Add(amount, new(big.Float).Mul(size, p))
			size.SetFloat64(0)
			break
		}
	}
	if size.Cmp(big.NewFloat(0)) > 0 {
		return constants.BigZero
	}
	return rfq.Denormalize(amount, to.Decimals())
}

func nativeRfqToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}

func str2BigInt(str string) *big.Int {
	res, _ := new(big.Int).SetString(str, 0)
	return res
}
