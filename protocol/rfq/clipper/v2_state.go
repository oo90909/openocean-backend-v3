package clipper

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

type quoteV2Request struct {
	ChainId           uint           `json:"chain_id"`
	InputAssetSymbol  string         `json:"input_asset_symbol"`
	OutputAssetSymbol string         `json:"output_asset_symbol"`
	PoolAddress       common.Address `json:"pool_address"`
	InputAmount       string         `json:"input_amount"`
	Destination       common.Address `json:"destination_address"`
	Sender            common.Address `json:"sender_address"`
	AuxData           string         `json:"aux_data"`
	//CallData          bool           `json:"calldata"`
	TimeInSeconds int64 `json:"time_in_seconds"`
}

type offchainStateV2 struct {
	Pools     []offchainState `json:"pools"`
	Timestamp time.Time       `json:"ts"`
}

func (cc *clipperClient) offchainStateV2(chainId chain.ChainId) (*offchainStateV2, error) {
	u := cc.apiUrl.JoinPath("rfq", "v2", "pool", strconv.Itoa(int(chainId)))
	q := u.Query()
	q.Set("fieldset", "offchain-data")
	u.RawQuery = q.Encode()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", "WD1Zlub6bX7xsSKBHxMWO5StuIMn831X9MFSpCRK")
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var state offchainStateV2
	err = json.Unmarshal(data, &state)
	if err != nil {
		return nil, err
	}
	state.Timestamp = time.Now()
	return &state, nil
}

func (cc *clipperClient) signV2(chainId chain.ChainId, request *quoteV2Request) (*sign, error) {
	u := cc.apiUrl.JoinPath("rfq", "v2", "quote-sign", strconv.Itoa(int(chainId)))
	q := u.Query()
	q.Set("chain_id", strconv.Itoa(int(chainId)))
	q.Set("pool_address", request.PoolAddress.Hex())
	q.Set("input_amount", request.InputAmount)
	q.Set("destination_address", request.Destination.Hex())
	q.Set("sender_address", request.Sender.Hex())
	q.Set("input_asset_symbol", request.InputAssetSymbol)
	q.Set("output_asset_symbol", request.OutputAssetSymbol)
	q.Set("calldata", "true")

	u.RawQuery = q.Encode()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", "WD1Zlub6bX7xsSKBHxMWO5StuIMn831X9MFSpCRK")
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
