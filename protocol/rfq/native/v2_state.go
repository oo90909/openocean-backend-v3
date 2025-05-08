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
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type orderBookV2 struct {
	Base        common.Address `json:"base_address"`
	Quote       common.Address `json:"quote_address"`
	BaseSymbol  string         `json:"base_symbol"`
	QuoteSymbol string         `json:"quote_symbol"`
	Levels      [][2]float64   `json:"levels"`
	Side        string         `json:"side"`
}

type signRequestV2 struct {
	TokenIn  common.Address
	TokenOut common.Address
	Amount   *big.Int
	Sender   common.Address
	Receiver common.Address
}

type signV2 struct {
	Success   bool      `json:"success"`
	Orders    []orderV2 `json:"orders"`
	WidgetFee struct {
		Signer       common.Address `json:"signer"`
		FeeRecipient common.Address `json:"feeRecipient"`
		FeeRate      *big.Int       `json:"feeRate"`
	} `json:"widgetFee"`
	WidgetFeeSignature    string     `json:"widgetFeeSignature"`
	Recipient             string     `json:"recipient"`
	Calldata              string     `json:"calldata"`
	AmountIn              string     `json:"amountIn"`
	AmountOut             string     `json:"amountOut"`
	ToWrap                bool       `json:"toWrap"`
	ToUnwrap              bool       `json:"toUnwrap"`
	FallbackSwapDataArray [][]byte   `json:"fallbackSwapDataArray"`
	Source                []*big.Int `json:"source"`
	FunctionCall          string     `json:"functionCall"`
	TxRequest             struct {
		Target   string `json:"target"`
		Calldata string `json:"calldata"`
		Value    string `json:"value"`
	} `json:"txRequest"`
}

type orderV2 struct {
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
	WidgetFee                  struct {
		Signer       common.Address `json:"signer"`
		FeeRecipient common.Address `json:"feeRecipient"`
		FeeRate      *big.Int       `json:"feeRate"`
	} `json:"widgetFee"`
	WidgetFeeSignature   string `json:"widgetFeeSignature"`
	ExternalSwapCalldata string `json:"externalSwapCalldata"`
}

type nativeV2Client struct {
	c         *http.Client
	apiUrl    *url.URL
	apiKey    string
	chainName string
}

func (cc *nativeV2Client) orderBook() ([]orderBookV2, error) {
	u := cc.apiUrl.JoinPath("v1", "orderbook")
	q := u.Query()
	q.Set("chain", cc.chainName)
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

	var orderbooks []orderBookV2
	err = json.Unmarshal(data, &orderbooks)
	if err != nil {
		return nil, err
	}
	return orderbooks, nil
}

func (cc *nativeV2Client) sign(request signRequestV2) (*signV2, error) {
	u := cc.apiUrl.JoinPath("v1", "firm-quote")
	q := u.Query()
	q.Set("src_chain", cc.chainName)
	q.Set("dst_chain", cc.chainName)
	q.Set("token_in", request.TokenIn.Hex())
	q.Set("token_out", request.TokenOut.Hex())
	q.Set("amount_wei", request.Amount.String())
	q.Set("from_address", request.Sender.Hex())
	q.Set("to_address", request.Receiver.Hex())
	q.Set("expiry_time", "60")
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

	var s signV2
	err = json.Unmarshal(data, &s)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

type levelsV2 struct {
	Prices [][2]*big.Float `json:"prices"`
}

type nativeV2RfqState struct {
	Levels    map[string]*levelsV2 `json:"levels"`
	Timestamp time.Time            `json:"ts"`
}

func (s *nativeV2RfqState) compute(from, to token.Token, input *big.Int) *big.Int {
	pair := fmt.Sprintf("%s%s%s", nativeRfqToken(from), constants.PairSep, nativeRfqToken(to))
	levels := s.Levels[pair]
	size := rfq.Normalize(input, from.Decimals())
	output := big.NewFloat(0)
	for i := range levels.Prices {
		q := levels.Prices[i][0]
		p := levels.Prices[i][1]
		if size.Cmp(q) > 0 {
			output = output.Add(output, new(big.Float).Mul(q, p))
			size = size.Sub(size, q)
		} else {
			output = output.Add(output, new(big.Float).Mul(size, p))
			size.SetFloat64(0)
			break
		}
	}
	if size.Cmp(big.NewFloat(0)) > 0 {
		return constants.BigZero
	}
	return rfq.Denormalize(output, to.Decimals())
}
