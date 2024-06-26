package hashflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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

type marketMakersV3 struct {
	MarketMakers []string `json:"marketMakers"`
}

type pairV3 struct {
	Base  common.Address `json:"baseToken"`
	Quote common.Address `json:"quoteToken"`
}

type levelV3 struct {
	Q string `json:"q"`
	P string `json:"p"`
}

type priceLevelV3 struct {
	Pair   pairV3    `json:"pair"`
	Levels []levelV3 `json:"levels"`
}

type priceLevelsV3 struct {
	Status string                    `json:"status"`
	Levels map[string][]priceLevelV3 `json:"levels"`
}

type signReqeustV3 struct {
	Source    string `json:"source"`
	BaseChain struct {
		ChainType string        `json:"chainType"`
		ChainId   chain.ChainId `json:"chainId"`
	} `json:"baseChain"`
	QuoteChan struct {
		ChainType string        `json:"chainType"`
		ChainId   chain.ChainId `json:"chainId"`
	} `json:"quoteChain"`
	Rfqs [1]struct {
		Base            common.Address `json:"baseToken"`
		Quote           common.Address `json:"quoteToken"`
		BaseAmount      string         `json:"baseTokenAmount"`
		Trader          common.Address `json:"trader"`
		EffectiveTrader common.Address `json:"effectiveTrader"`
		MarketMakers    []string       `json:"marketMakers"`
	} `json:"rfqs"`
}

type signV3 struct {
	Status string `json:"status"`
	Err    struct {
		Code int    `json:"code"`
		Msg  string `json:"message"`
	} `json:"error"`
	Id     string `json:"rfqId"`
	Quotes []struct {
		Quote struct {
			Base            common.Address `json:"baseToken"`
			Quote           common.Address `json:"quoteToken"`
			BaseAmount      string         `json:"baseTokenAmount"`
			QuoteAmount     string         `json:"quoteTokenAmount"`
			Trader          common.Address `json:"trader"`
			EffectiveTrader common.Address `json:"effectiveTrader"`
			TxId            string         `json:"txid"`
			Pool            common.Address `json:"pool"`
			Expiry          *big.Int       `json:"quoteExpiry"`
			Nonce           *big.Int       `json:"nonce"`
			ExternalAccount common.Address `json:"externalAccount"`
		} `json:"quoteData"`
		Signature string `json:"signature"`
	} `json:"quotes"`
}

type hashflowV3Client struct {
	c       *http.Client
	apiUrl  *url.URL
	authKey string
}

func (hc *hashflowV3Client) marketMakers(chainId chain.ChainId) (*marketMakersV3, error) {
	u := hc.apiUrl.JoinPath("taker", "v3", "market-makers")
	q := u.Query()
	q.Set("source", "openocean")
	q.Set("baseChainType", "evm")
	q.Set("baseChainId", strconv.Itoa(int(chainId)))
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("Authorization", hc.authKey)

	res, err := hc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var mm marketMakersV3
	err = json.Unmarshal(data, &mm)
	if err != nil {
		return nil, err
	}
	return &mm, nil
}

func (hc *hashflowV3Client) priceLevels(chainId chain.ChainId, marketMakers []string) (*priceLevelsV3, error) {
	u := hc.apiUrl.JoinPath("taker", "v3", "price-levels")
	q := u.Query()
	q.Set("source", "openocean")
	q.Set("baseChainType", "evm")
	q.Set("baseChainId", strconv.Itoa(int(chainId)))
	for _, mm := range marketMakers {
		q.Add("marketMakers[]", mm)
	}
	u.RawQuery = q.Encode()
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("Authorization", hc.authKey)

	res, err := hc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var levels priceLevelsV3
	err = json.Unmarshal(data, &levels)
	if err != nil {
		return nil, err
	}
	return &levels, nil
}

func (hc *hashflowV3Client) sign(request *signReqeustV3) (*signV3, error) {
	u := hc.apiUrl.JoinPath("taker", "v3", "rfq")
	data, _ := json.Marshal(request)
	req, _ := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(data))
	req.Header.Set("Authorization", hc.authKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := hc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err = io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var sign signV3
	err = json.Unmarshal(data, &sign)
	if err != nil {
		return nil, err
	}
	return &sign, nil
}

type price struct {
	Q *big.Float `json:"q"`
	P *big.Float `json:"p"`
}

type hashflowV3State struct {
	Levels    map[string][]price `json:"levels,omitempty"`
	Pauser    *rfq.RfqPauser     `json:"pauser"`
	Timestamp time.Time          `json:"ts"`
}

func (s *hashflowV3State) compute(from, to token.Token, input *big.Int) *big.Int {
	pair := fmt.Sprintf("%s%s%s", hashflowToken(from), constants.PairSep, hashflowToken(to))
	prices := s.Levels[pair]
	size := rfq.Normalize(input, from.Decimals())
	if size.Cmp(prices[0].Q) < 0 {
		// check the minimum size
		return constants.BigZero
	}
	output := big.NewFloat(0)
	for i := range prices {
		q := prices[i].Q
		p := prices[i].P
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

func hashflowToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}
