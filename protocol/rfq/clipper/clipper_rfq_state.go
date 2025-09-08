package clipper

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type pool struct {
	ChainId              uint           `json:"chain_id"`
	Address              common.Address `json:"address"`
	K                    float64        `json:"k"`
	DefaultTimeInSeconds int64          `json:"default_time_in_seconds"`
}

type asset struct {
	Address       common.Address `json:"address"`
	Name          string         `json:"name"`
	PriceInUsd    float64        `json:"price_in_usd"`
	ListingWeight float64        `json:"listing_weight"`
}

type pair struct {
	Assets           []string `json:"assets"`
	FeeInBasisPoints float64  `json:"fee_in_basis_points"`
}

type offchainState struct {
	Pool      pool      `json:"pool"`
	Assets    []asset   `json:"assets"`
	Pairs     []pair    `json:"pairs"`
	Timestamp time.Time `json:"ts"`
}

func (os *offchainState) assetsOf(t token.Token) *asset {
	for i := range os.Assets {
		if os.Assets[i].Address == t.Address() {
			return &os.Assets[i]
		}
	}
	return nil
}

func (os *offchainState) pairFee(from, to *asset) float64 {
	for i := range os.Pairs {
		assets := os.Pairs[i].Assets
		if (assets[0] == from.Name && assets[1] == to.Name) || (assets[0] == to.Name && assets[1] == from.Name) {
			return os.Pairs[i].FeeInBasisPoints
		}
	}
	panic("unsupported pair")
}

type quote struct {
	Id        string `json:"id"`
	GoodUntil int64  `json:"good_until"`
}

type quoteRequest struct {
	ChainId           uint   `json:"chain_id"`
	InputAssetSymbol  string `json:"input_asset_symbol"`
	OutputAssetSymbol string `json:"output_asset_symbol"`
	InputAmount       string `json:"input_amount"`
	TimeInSeconds     int64  `json:"time_in_seconds"`
}

type sign struct {
	ChainId      uint           `json:"chain_id"`
	InputAsset   common.Address `json:"input_asset_address"`
	OutputAsset  common.Address `json:"output_asset_address"`
	InputAmount  string         `json:"input_amount"`
	OutputAmount string         `json:"output_amount"`
	GoodUntil    string         `json:"good_until"`
	Destination  common.Address `json:"destination_address"`
	Signature    struct {
		V uint8  `json:"v"`
		R string `json:"r"`
		S string `json:"s"`
	} `json:"signature"`
	Exchange common.Address `json:"clipper_exchange_address"`
	CallData string         `json:"calldata"` //v2
}

type signRequest struct {
	QuoteId     string         `json:"quote_id"`
	Destination common.Address `json:"destination_address"`
	Sender      common.Address `json:"sender_address"`
}

type clipperClient struct {
	c      *http.Client
	apiUrl *url.URL
}

func (cc *clipperClient) offchainState(chainId chain.ChainId) (*offchainState, error) {
	u := cc.apiUrl.JoinPath("rfq", "pool")
	q := u.Query()
	q.Set("chain_id", strconv.Itoa(int(chainId)))
	q.Set("fieldset", "offchain-data")
	u.RawQuery = q.Encode()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth("openocean-api", "r3_aQj.Q_P3QjXZQhMJzT7m9ZEDoCt8X")
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var state offchainState
	err = json.Unmarshal(data, &state)
	if err != nil {
		return nil, err
	}
	state.Timestamp = time.Now()
	return &state, nil
}

func (cc *clipperClient) quote(request *quoteRequest) (*quote, error) {
	u := cc.apiUrl.JoinPath("rfq", "quote")
	data, _ := json.Marshal(request)
	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth("openocean-api", "r3_aQj.Q_P3QjXZQhMJzT7m9ZEDoCt8X")
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err = io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var q quote
	err = json.Unmarshal(data, &q)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (cc *clipperClient) sign(request *signRequest) (*sign, error) {
	u := cc.apiUrl.JoinPath("rfq", "sign")
	data, _ := json.Marshal(request)
	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth("openocean-api", "r3_aQj.Q_P3QjXZQhMJzT7m9ZEDoCt8X")
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err = io.ReadAll(res.Body)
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

type clipperRfqState struct {
	Balances []*big.Int                        `json:"bals"`
	Offchain *rfq.OffchainState[offchainState] `json:"offchain,omitempty"`
}

func (s *clipperRfqState) compute(from, to token.Token, fromIndex, toIndex int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	offchain := s.Offchain.Get()
	assetX := offchain.assetsOf(from)
	assetY := offchain.assetsOf(to)
	if assetX == nil || assetY == nil {
		return constants.BigZero
	}

	pairFee := offchain.pairFee(assetX, assetY)
	m := (10000 - pairFee) / 10000
	inX := normalize(input, from.Decimals())
	adjustedInX := inX * m

	qX := normalize(s.Balances[fromIndex], from.Decimals())
	qY := normalize(s.Balances[toIndex], to.Decimals())
	k := offchain.Pool.K
	pX := assetX.PriceInUsd
	wX := assetX.ListingWeight
	pY := assetY.PriceInUsd
	wY := assetY.ListingWeight

	guessedOutY := (adjustedInX * pX) / pY
	initialUtility := math.Pow(pX*qX, 1-k)/math.Pow(wX, k) + math.Pow(pY*qY, 1-k)/math.Pow(wY, k)
	newXUtility := math.Pow(pX*(qX+adjustedInX), 1-k) / math.Pow(wX, k)

	// https://github.com/vlmlee/Root-Finding/blob/master/newton-raphson.js
	outY := newtonRaphson(guessedOutY, 1e-6, 10, 1e-8, func(v float64) float64 {
		return initialUtility - newXUtility - math.Pow(pY*(qY-v), 1-k)/math.Pow(wY, k)
	})
	outY = math.Min(outY, inX*pX/pY)
	output = denormalize(outY, to.Decimals())
	return
}

func normalize(value *big.Int, decimals uint8) float64 {
	r, _ := rfq.Normalize(value, decimals).Float64()
	return r
}

func denormalize(value float64, decimals uint8) *big.Int {
	return rfq.Denormalize(big.NewFloat(value), decimals)
}

func newtonRaphson(guess, increment float64, iteration int, eps float64, f func(v float64) float64) float64 {
	rootFound := false
	for i := 0; i < iteration+1; i++ {
		fPrime := (f(guess+increment/2) - f(guess-increment/2)) / increment
		guess += -f(guess) / fPrime
		if math.Abs(f(guess)) <= eps {
			rootFound = true
			break
		}
	}
	if rootFound {
		return guess
	}
	return 0
}
