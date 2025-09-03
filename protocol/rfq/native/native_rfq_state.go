package native

import (
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type chains struct {
	ChainId uint   `json:"chainId"`
	Chain   string `json:"chain"`
}

type orderBook struct {
	Base          common.Address `json:"base_address"`
	Quote         common.Address `json:"quote_address"`
	Levels        [][2]float64   `json:"levels"`
	Side          string         `json:"side"`
	MinimumInBase float64        `json:"minimum_in_base"`
}

type signRequest struct {
	Chain    string
	TokenIn  common.Address
	TokenOut common.Address
	Amount   *big.Int
	Sender   common.Address
	Receiver common.Address
}

type sign struct {
	Success   bool    `json:"success"`
	Orders    []order `json:"orders"`
	WidgetFee struct {
		Signer       common.Address `json:"signer"`
		FeeRecipient common.Address `json:"feeRecipient"`
		FeeRate      *big.Int       `json:"feeRate"`
	} `json:"widgetFee"`
	WidgetFeeSignature    string   `json:"widgetFeeSignature"`
	Recipient             string   `json:"recipient"`
	Calldata              string   `json:"calldata"`
	AmountIn              string   `json:"amountIn"`
	AmountOut             string   `json:"amountOut"`
	ToWrap                bool     `json:"toWrap"`
	ToUnwrap              bool     `json:"toUnwrap"`
	FallbackSwapDataArray [][]byte `json:"fallbackSwapDataArray"`
	Source                string   `json:"source"`
	FunctionCall          string   `json:"functionCall"`
	TxRequest             struct {
		Target   string `json:"target"`
		Calldata string `json:"calldata"`
		Value    string `json:"value"`
	} `json:"txRequest"`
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
	WidgetFee                  struct {
		Signer       common.Address `json:"signer"`
		FeeRecipient common.Address `json:"feeRecipient"`
		FeeRate      string         `json:"feeRate"`
	} `json:"widgetFee"`
	WidgetFeeSignature   string `json:"widgetFeeSignature"`
	ExternalSwapCalldata string `json:"externalSwapCalldata"`
}

type nativeClient struct {
	c      *http.Client
	apiUrl *url.URL
	apiKey string
}

func (cc *nativeClient) chains() ([]chains, error) {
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

	var chains []chains
	err = json.Unmarshal(data, &chains)
	if err != nil {
		return nil, err
	}
	return chains, nil
}

func (cc *nativeClient) orderBook(chainId chain.ChainId) ([]orderBook, error) {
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

func (cc *nativeClient) sign(request signRequest) (*sign, error) {
	u := cc.apiUrl.JoinPath("v1", "firm-quote")
	q := u.Query()
	q.Set("chain", request.Chain)
	q.Set("token_in", request.TokenIn.Hex())
	q.Set("token_out", request.TokenOut.Hex())
	q.Set("amount_wei", request.Amount.String())
	q.Set("from_address", request.Sender.Hex())
	q.Set("to_address", request.Receiver.Hex())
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

type levels struct {
	Prices  [][2]*big.Float `json:"prices"`
	Minimum *big.Float      `json:"min"`
}

type nativeRfqState struct {
	Levels    map[string]*levels `json:"levels"`
	Pauser    *rfq.RfqPauser     `json:"p"`
	Timestamp time.Time          `json:"ts"`
}

func (s *nativeRfqState) compute(from, to token.Token, input *big.Int) *big.Int {
	pair := strings.Join([]string{nativeRfqToken(from), nativeRfqToken(to)}, constants.PairSep)
	levels := s.Levels[pair]
	size := rfq.Normalize(input, from.Decimals())
	if size.Cmp(levels.Minimum) < 0 || len(levels.Prices) == 0 {
		// check the minimum size
		return constants.BigZero
	}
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

func nativeRfqToken(t token.Token) string {
	return token.NativeAsHex(t, constants.EthAddress)
}
