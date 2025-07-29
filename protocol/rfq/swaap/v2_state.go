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

type priceLevels struct {
	Bids []priceLevel `json:"bids"`
	Asks []priceLevel `json:"asks"`
}

type prices struct {
	Levels  map[string]priceLevels `json:"levels"`
	Success bool                   `json:"success"`
}

type quoteRequest struct {
	Origin       common.Address `json:"origin"`
	Sender       common.Address `json:"sender"`
	Recipient    common.Address `json:"recipient"`
	Timestamp    int64          `json:"timestamp"`
	OrderType    uint8          `json:"order_type"`
	TokenIn      common.Address `json:"token_in"`
	TokenOut     common.Address `json:"token_out"`
	Amount       string         `json:"amount"`
	Tolerance    float64        `json:"tolerance"`
	NetworkID    chain.ChainId  `json:"network_id"`
	ReferralFees float64        `json:"referral_fees"`
}

type quote struct {
	Expiration uint64         `json:"expiration"`
	Success    bool           `json:"success"`
	Calldata   string         `json:"calldata"`
	Router     common.Address `json:"router"`
}

type swaapClient struct {
	c      *http.Client
	apiUrl *url.URL
	apiKey string
}

func (cc *swaapClient) prices(chainId chain.ChainId) (*prices, error) {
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

	var p prices
	err = json.Unmarshal(data, &p)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal prices response: %v, request: %v, error: %w", string(data), u.String(), err)
	}
	return &p, nil
}

func (cc *swaapClient) quote(request *quoteRequest) (*quote, error) {
	u := cc.apiUrl.JoinPath("v1", "rfq", "quote")
	rq, _ := json.Marshal(request)
	req, _ := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(rq))
	req.Header.Set("x-api-key", cc.apiKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	rp, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var q quote
	err = json.Unmarshal(rp, &q)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal quote response: %v, request: %v, error: %w", string(rp), string(rq), err)
	}
	if !q.Success {
		return nil, fmt.Errorf("failed to call quote api response: %v, request: %v", string(rp), string(rq))
	}
	return &q, nil
}

type level struct {
	Q *big.Float `json:"q"`
	P *big.Float `json:"p"`
}

type swaapRfqState struct {
	Levels    map[string][]level `json:"levels"`
	Pauser    *rfq.RfqPauser     `json:"p"`
	Timestamp time.Time          `json:"ts"`
}

func (s *swaapRfqState) compute(from, to token.Token, input *big.Int) *big.Int {
	size := rfq.Normalize(input, from.Decimals())

	pair := fmt.Sprintf("%s%s%s", swaapRfqToken(from), constants.PairSep, swaapRfqToken(to))
	levels := s.Levels[pair]
	output := big.NewFloat(0)
	delta := big.NewFloat(0)
	for i := range levels {
		delta = delta.Sub(levels[i].Q, delta)
		if delta.Cmp(size) <= 0 {
			output = output.Add(output, new(big.Float).Mul(delta, levels[i].P))
			size = size.Sub(size, delta)
			delta.Set(levels[i].Q)
		} else {
			output = output.Add(output, new(big.Float).Mul(size, levels[i].P))
			size.SetFloat64(0)
			break
		}
	}
	if size.Cmp(big.NewFloat(0)) > 0 {
		return constants.BigZero
	}
	return rfq.Denormalize(output, to.Decimals())
}

func swaapRfqToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}
