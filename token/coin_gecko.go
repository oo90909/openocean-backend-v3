package token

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
	"github.com/rs/zerolog"
)

type coinGeckoConfig struct {
	platform string
	against  string // if the native token is supported by coin gecko's /simple/supported_vs_currencies, use that, otherwise use usd
}

var coinGeckoConfigs = map[chain.ChainId]coinGeckoConfig{
	chain.Rootstock: {platform: "rootstock", against: "btc"},
	chain.Zksync:    {platform: "zksync", against: "eth"},
	chain.Bera:      {platform: "berachain", against: "usd"},
	chain.Gnosis:    {platform: "xdai", against: "usd"},
	chain.Hyper:     {platform: "hyperevm", against: "usd"},
	chain.Uni:       {platform: "unichain", against: "eth"},
	chain.Sonic:     {platform: "sonic", against: "usd"},
	chain.Linea:     {platform: "linea", against: "eth"},
	chain.Aurora:    {platform: "aurora", against: "eth"},
	chain.Telos:     {platform: "telos", against: "usd"},
	chain.Sei:       {platform: "sei-v2", against: "usd"},
	chain.Scroll:    {platform: "scroll", against: "eth"},
	chain.Metis:     {platform: "metis-andromeda", against: "usd"},
	chain.PolygonZk: {platform: "polygon-zkevm", against: "eth"},
	chain.Mantle:    {platform: "mantle", against: "usd"},
	chain.Manta:     {platform: "manta-pacific", against: "eth"},
	chain.Blast:     {platform: "blast", against: "eth"},
	chain.Mode:      {platform: "mode", against: "eth"},
	chain.Gravity:   {platform: "gravity-alpha", against: "usd"},
	chain.Ape:       {platform: "apechain", against: "usd"},
	chain.Flare:     {platform: "flare-network", against: "usd"},
	chain.Swell:     {platform: "swellchain", against: "eth"},
	chain.Plume:     {platform: "plume-network", against: "usd"},
	chain.Tac:       {platform: "tac", against: "usd"},
	chain.Plasma:    {platform: "plasma", against: "usd"},
	chain.OpBnb:     {platform: "opbnb", against: "usd"},
	chain.Monad:     {platform: "monad", against: "usd"},
}

type coinGeckoPrices map[string]map[string]float64

func (p coinGeckoPrices) get(address, against string) (price float64, ok bool) {
	v, ok := p[address]
	if !ok {
		return
	}
	price, ok = v[against]
	return
}

type coinGeckoClient struct {
	c      *http.Client
	apiUrl *url.URL
}

func (cc *coinGeckoClient) tokenPrice(config coinGeckoConfig, tokens ...string) (coinGeckoPrices, error) {
	u := cc.apiUrl.JoinPath("simple", "token_price", config.platform)
	q := u.Query()
	q.Set("contract_addresses", strings.Join(tokens, ","))
	q.Set("vs_currencies", config.against)
	u.RawQuery = q.Encode()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	// req.Header.Add("X-Cg-Pro-Api-Key", "CG-uTygJK2Vmnqxn3VNZ9VZcqfL") // TODO config file
	req.Header.Add("x-api-key", "M4q_SjIRYpSXpPhPU6UHbUcN4bE8l72rV1OOv5tl_bI") // TODO config file
	res, err := cc.c.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var prices coinGeckoPrices
	err = json.Unmarshal(data, &prices)
	if err != nil {
		return nil, err
	}
	return prices, nil
}

type coinGeckoOracle struct {
	chainId chain.ChainId
	client  *coinGeckoClient
	logger  zerolog.Logger
}

func newCoinGeckoOracle(chainId chain.ChainId) *coinGeckoOracle {
	// apiUrl, _ := url.Parse("https://pro-api.coingecko.com/api/v3")
	apiUrl, _ := url.Parse("https://api.uniblock.dev/direct/v1/CoinGecko")
	return &coinGeckoOracle{
		chainId: chainId,
		client: &coinGeckoClient{
			// c: &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: func(r *http.Request) (*url.URL, error) {
			// 	return url.Parse("http://localhost:1087")
			// }}},
			c:      &http.Client{Timeout: 15 * time.Second},
			apiUrl: apiUrl,
		},
		logger: chainId.Logger().With().Str("scope", "coinGecko").Logger(),
	}
}

func (o *coinGeckoOracle) ChainId() chain.ChainId {
	return o.chainId
}

func (o *coinGeckoOracle) PricesToNative(tokens ...Token) []*big.Int {
	results := make([]*big.Int, len(tokens))
	if len(tokens) > 0 {
		native := EtherOnChain(o.chainId)
		wrapper := native.Wrapped()
		addresses := make([]string, 0, len(tokens))
		for _, t := range tokens {
			if !t.Equals(native) && !t.Equals(wrapper) {
				addresses = append(addresses, strings.ToLower(t.Hex()))
			}
		}

		conf := coinGeckoConfigs[o.chainId]
		if conf.against == "usd" {
			// use usd as pivot to calculate the price against the native token
			addresses = append([]string{strings.ToLower(wrapper.Hex())}, addresses...)
		}
		if prices, err := o.client.tokenPrice(conf, addresses...); err == nil {
			idx := 0

			var pivot *big.Float
			if conf.against == "usd" {
				p, ok := prices.get(addresses[0], conf.against)
				if !ok || p == 0 {
					return results
				}
				pivot = big.NewFloat(p)
				idx++
			}

			for i, t := range tokens {
				if t.Equals(native) || t.Equals(wrapper) {
					results[i] = new(big.Int).Set(constants.BigPows[18])
				} else {
					if p, ok := prices.get(addresses[idx], conf.against); !ok || p == 0 {
						results[i] = constants.BigZero
					} else {
						price := big.NewFloat(p)
						if pivot != nil {
							price = price.Quo(pivot, price)
						} else {
							price = price.Quo(constants.FloatOne, price)
						}
						price = price.Mul(price, new(big.Float).SetInt(constants.BigPows[t.Decimals()]))
						if price.Cmp(constants.FloatOne) < 0 {
							price.Set(constants.FloatOne)
						}
						results[i], _ = price.Int(nil)
					}
					idx++
				}
			}
		} else {
			o.logger.Error().Err(err).Send()
		}
	}
	return results
}

func (o *coinGeckoOracle) PricesToUsd(tokens ...Token) []float64 {
	results := make([]float64, len(tokens))
	if len(tokens) > 0 {
		addresses := make([]string, 0, len(tokens))
		for _, t := range tokens {
			addresses = append(addresses, strings.ToLower(t.Hex()))
		}

		conf := coinGeckoConfigs[o.chainId]
		conf.against = "usd"
		if prices, err := o.client.tokenPrice(conf, addresses...); err == nil {
			for i, address := range addresses {
				if v, ok := prices[address]; ok {
					results[i] = v[conf.against]
				}
			}
		} else {
			o.logger.Error().Err(err).Send()
		}
	}
	return results
}
