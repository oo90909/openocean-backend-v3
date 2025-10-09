package bebop

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"backend.v3/constants"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

type quoteRequest struct {
	SellTokens      common.Address `json:"sell_tokens"`
	BuyTokens       common.Address `json:"buy_tokens"`
	SellAmounts     string         `json:"sell_amounts"`
	TakerAddress    common.Address `json:"taker_address"`
	ReceiverAddress common.Address `json:"receiver_address"`
	OriginAddress   common.Address `json:"origin_address"`
}

type tx struct {
	To       string `json:"to"`
	Value    string `json:"value"`
	Data     string `json:"data"`
	From     string `json:"from"`
	Gas      int    `json:"gas"`
	GasPrice int    `json:"gasPrice"`
}

type TokenInfo struct {
	Amount            string  `json:"amount"`
	Decimals          int     `json:"decimals"`
	PriceUsd          float64 `json:"priceUsd"`
	Symbol            string  `json:"symbol"`
	MinimumAmount     string  `json:"minimumAmount"`
	Price             float64 `json:"price"`
	PriceBeforeFee    float64 `json:"priceBeforeFee"`
	AmountBeforeFee   string  `json:"amountBeforeFee"`
	DeltaFromExpected float64 `json:"deltaFromExpected"`
}

type quoteResponse struct {
	RequestID    string  `json:"requestId"`
	Type         string  `json:"type"`
	Status       string  `json:"status"`
	QuoteID      string  `json:"quoteId"`
	ChainID      int     `json:"chainId"`
	ApprovalType string  `json:"approvalType"`
	NativeToken  string  `json:"nativeToken"`
	Taker        string  `json:"taker"`
	Receiver     string  `json:"receiver"`
	Expiry       int64   `json:"expiry"`
	Slippage     float64 `json:"slippage"`
	GasFee       struct {
		Native string  `json:"native"`
		Usd    float64 `json:"usd"`
	} `json:"gasFee"`
	BuyTokens          map[string]TokenInfo `json:"buyTokens"`
	SellTokens         map[string]TokenInfo `json:"sellTokens"`
	SettlementAddress  common.Address       `json:"settlementAddress"`
	ApprovalTarget     string               `json:"approvalTarget"`
	RequiredSignatures []string             `json:"requiredSignatures"`
	PriceImpact        float64              `json:"priceImpact"`
	Warnings           []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"warnings"`
	Tx     tx       `json:"tx"`
	Makers []string `json:"makers"`
	ToSign struct {
		PartnerID      int    `json:"partner_id"`
		Expiry         int64  `json:"expiry"`
		TakerAddress   string `json:"taker_address"`
		MakerAddress   string `json:"maker_address"`
		MakerNonce     string `json:"maker_nonce"`
		TakerToken     string `json:"taker_token"`
		MakerToken     string `json:"maker_token"`
		TakerAmount    string `json:"taker_amount"`
		MakerAmount    string `json:"maker_amount"`
		Receiver       string `json:"receiver"`
		PackedCommands string `json:"packed_commands"`
	} `json:"toSign"`
	OnchainOrderType  string `json:"onchainOrderType"`
	PartialFillOffset int    `json:"partialFillOffset"`
	Error             struct {
		ErrorCode int    `json:"errorCode"`
		Message   string `json:"message"`
		RequestId string `json:"requestId"`
	} `json:"error"`
}

type bebopClient struct {
	c         *http.Client
	apiUrl    *url.URL
	apiKey    string
	apiSource string

	w        *websocket.Conn
	wsUrl    *url.URL
	wsKey    string
	wsSource string
}

func (cc *bebopClient) quote(chain string, request *quoteRequest) (*quoteResponse, error) {
	u := cc.apiUrl.JoinPath("pmm", chain, "v3", "quote")
	q := u.Query()
	q.Set("taker_address", request.TakerAddress.Hex())
	q.Set("receiver_address", request.ReceiverAddress.Hex())
	q.Set("origin_address", request.OriginAddress.Hex())
	q.Set("buy_tokens", request.BuyTokens.Hex())
	q.Set("sell_tokens", request.SellTokens.Hex())
	q.Set("sell_amounts", request.SellAmounts)
	q.Set("source", cc.apiSource)
	q.Set("gasless", "false")
	q.Set("skip_validation", "true")
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("source-auth", cc.apiKey)
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var qr quoteResponse
	err = json.Unmarshal(data, &qr)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal quote response: %v, request: %v, error: %w", string(data), u.String(), err)
	}
	if qr.Error.ErrorCode != 0 {
		return nil, fmt.Errorf("failed to call quote api response: %v, request: %v", string(data), u.String())
	}
	return &qr, nil
}

func (cc *bebopClient) initWebSocket(chain string) error {
	u := cc.wsUrl.JoinPath("pmm", chain, "v3", "pricing")
	q := u.Query()
	q.Set("format", "protobuf")
	u.RawQuery = q.Encode()
	headers := make(http.Header)
	headers.Set("authorization", cc.wsKey)
	headers.Set("name", cc.wsSource)
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), headers)
	cc.w = conn
	return err
}

type level struct {
	Q *big.Float `json:"q"`
	P *big.Float `json:"p"`
}

type bebopRfqState struct {
	Levels    map[string][]level `json:"levels"`
	Timestamp time.Time          `json:"ts"`
	Pauser    *rfq.RfqPauser     `json:"p"`
}

func (s *bebopRfqState) compute(from, to token.Token, input *big.Int) *big.Int {
	size := rfq.Normalize(input, from.Decimals())

	pair := strings.Join([]string{bebopRfqToken(from), bebopRfqToken(to)}, constants.PairSep)
	levels := s.Levels[pair]
	output := big.NewFloat(0)
	for i := range levels {
		q := levels[i].Q
		p := levels[i].P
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

func parseProtoMessage(data []byte) (*BebopPricingUpdate, error) {
	msg := &BebopPricingUpdate{}
	if err := proto.Unmarshal(data, msg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal protobuf: %v", err)
	}
	return msg, nil
}

func bebopRfqToken(t token.Token) string {
	return token.NativeAsHex(t, constants.ZeroAddress)
}
