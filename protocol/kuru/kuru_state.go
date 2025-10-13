package kuru

import (
	"bytes"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common"
)

type kuruState struct {
	Invalid      bool            `json:"inv,omitempty"`
	MarketParams *marketParams   `json:"p"`
	VaultParams  *vaultParams    `json:"v"`
	Bids         [][2]*big.Float `json:"bs"`
	Asks         [][2]*big.Float `json:"as"`
}

type marketParams struct {
	PricePrecision *big.Int `json:"pp"`
	SizePrecision  *big.Int `json:"sp"`
	MinSize        *big.Int `json:"mins"`
	MaxSize        *big.Int `json:"maxs"`
	TakerFeeBps    *big.Int `json:"tf"`
}

type vaultParams struct {
	KuruAmmVault           common.Address `json:"kav"`
	VaultBestBid           *big.Int       `json:"vbb"`
	BidPartiallyFilledSize *big.Int       `json:"bpfs"`
	VaultBestAsk           *big.Int       `json:"vba"`
	AskPartiallyFilledSize *big.Int       `json:"apfs"`
	VaultBidOrderSize      *big.Int       `json:"vbos"`
	VaultAskOrderSize      *big.Int       `json:"vaos"`
	Spread                 *big.Int       `json:"s"`
}

func (s *kuruState) sell(size *big.Float) *big.Float {
	takerFeeBps := new(big.Float).Quo(new(big.Float).SetInt(s.MarketParams.TakerFeeBps), big.NewFloat(10000))
	remainingBase := size
	output := big.NewFloat(0)
	for _, bid := range s.Bids {
		price := bid[0]
		orderSize := bid[1]
		if remainingBase.Sign() <= 0 {
			break
		}
		if remainingBase.Cmp(orderSize) >= 0 {
			output.Add(output, new(big.Float).Mul(orderSize, price))
			remainingBase.Sub(remainingBase, orderSize)
		} else {
			output.Add(output, new(big.Float).Mul(remainingBase, price))
			remainingBase = big.NewFloat(0)
		}
	}
	return new(big.Float).Mul(output, new(big.Float).Sub(big.NewFloat(1), takerFeeBps))
}

func (s *kuruState) buy(size *big.Float) *big.Float {
	takerFeeBps := new(big.Float).Quo(new(big.Float).SetInt(s.MarketParams.TakerFeeBps), big.NewFloat(10000))
	remainingQuote := size
	output := big.NewFloat(0)
	for _, ask := range s.Asks {
		price := ask[0]
		orderSize := ask[1]
		if remainingQuote.Sign() <= 0 {
			break
		}
		orderValueInQuote := new(big.Float).Mul(price, orderSize)

		if remainingQuote.Cmp(orderValueInQuote) >= 0 {
			output.Add(output, orderSize)
			remainingQuote.Sub(remainingQuote, orderValueInQuote)
		} else {
			output.Add(output, new(big.Float).Quo(remainingQuote, price))
			remainingQuote = big.NewFloat(0)
		}
	}
	return new(big.Float).Mul(output, new(big.Float).Sub(big.NewFloat(1), takerFeeBps))
}

type kuruClient struct {
	c      *http.Client
	apiUrl *url.URL
}

type MarketResp struct {
	PairData []PairData `json:"data"`
}

type PairData struct {
	BaseAsset   common.Address `json:"baseasset"`
	QuoteAsset  common.Address `json:"quoteasset"`
	Market      common.Address `json:"market"`
	TriggerTime time.Time      `json:"triggertime"`
}

type MarketRequest struct {
	Pairs []Pair `json:"pairs"`
}

type Pair struct {
	BaseToken  string `json:"baseToken"`
	QuoteToken string `json:"quoteToken"`
}

func (cc *kuruClient) markets(pairs []string) (*MarketResp, error) {
	var reqPairs []Pair
	for _, pair := range pairs {
		tokens := strings.Split(pair, constants.PairSep)
		reqPairs = append(reqPairs,
			Pair{BaseToken: tokens[0], QuoteToken: tokens[1]},
			Pair{BaseToken: tokens[1], QuoteToken: tokens[0]},
		)
	}
	rq, _ := json.Marshal(MarketRequest{Pairs: reqPairs})
	u := cc.apiUrl.JoinPath("api", "v1", "markets", "filtered")
	req, _ := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(rq))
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

	var market MarketResp
	json.Unmarshal(rp, &market)
	return &market, nil
}

func (s *kuruState) normalizeL2OrderBook(data string) {
	if len(data) < 64 {
		s.Invalid = true
		return
	}
	pricePrecision := s.MarketParams.PricePrecision
	sizePrecision := s.MarketParams.SizePrecision

	// blockNumber: first 64 bytes
	offset := 64
	manualBids := [][2]*big.Float{}
	manualAsks := [][2]*big.Float{}
	// Decode bids
	for offset+128 <= len(data) {
		price, _ := new(big.Int).SetString(data[offset:offset+64], 16)
		offset += 64
		if price.Sign() == 0 {
			break
		}
		size, _ := new(big.Int).SetString(data[offset:offset+64], 16)
		offset += 64
		manualBids = append(manualBids, [2]*big.Float{formatUnits(price, pricePrecision), formatUnits(size, sizePrecision)})
	}

	// Decode asks
	for offset+128 <= len(data) {
		price, _ := new(big.Int).SetString(data[offset:offset+64], 16)
		offset += 64
		if price.Sign() == 0 {
			break
		}
		size, _ := new(big.Int).SetString(data[offset:offset+64], 16)
		offset += 64
		manualAsks = append(manualAsks, [2]*big.Float{formatUnits(price, pricePrecision), formatUnits(size, sizePrecision)})
	}

	ammBids, ammAsks := s.ammPrices()

	combinedBids := combinePrices(manualBids, ammBids)
	combinedAsks := combinePrices(manualAsks, ammAsks)
	sort.Slice(combinedBids, func(i, j int) bool { return combinedBids[i][0].Cmp(combinedBids[j][0]) > 0 })
	sort.Slice(combinedAsks, func(i, j int) bool { return combinedAsks[i][0].Cmp(combinedAsks[j][0]) < 0 })

	s.Bids = combinedBids
	s.Asks = combinedAsks
	s.Invalid = false
}

func (s *kuruState) ammPrices() (bids [][2]*big.Float, asks [][2]*big.Float) {
	vault := s.VaultParams
	if vault.VaultBidOrderSize.Sign() == 0 || vault.KuruAmmVault == constants.ZeroAddress {
		return [][2]*big.Float{}, [][2]*big.Float{}
	}

	sizePrecision := s.MarketParams.SizePrecision
	spreadConstant := new(big.Int).Div(vault.Spread, big.NewInt(10))

	// Calculate remaining sizes at current price levels
	firstBidOrderSize := new(big.Int).Sub(vault.VaultBidOrderSize, vault.BidPartiallyFilledSize)
	firstAskOrderSize := new(big.Int).Sub(vault.VaultAskOrderSize, vault.AskPartiallyFilledSize)

	currentBidPrice := new(big.Int).Set(vault.VaultBestBid)
	currentAskPrice := new(big.Int).Set(vault.VaultBestAsk)
	currentBidSize := new(big.Int).Set(vault.VaultBidOrderSize)
	currentAskSize := new(big.Int).Set(vault.VaultAskOrderSize)

	// Add vault bid orders to AMM prices
	for i := 0; i < 300; i++ {
		if currentBidPrice.Sign() == 0 {
			break
		}
		size := currentBidSize
		if i == 0 {
			size = firstBidOrderSize
		}
		bids = append(bids, [2]*big.Float{
			formatUnits(currentBidPrice, constants.BigPows[18]),
			formatUnits(size, sizePrecision),
		})

		// Next bid price = currentPrice * 1000 / (1000 + spreadConstant)
		den := new(big.Int).Add(big.NewInt(1000), spreadConstant)
		currentBidPrice = mulDivRound(currentBidPrice, big.NewInt(1000), den)

		// Next bid size = currentSize * (2000 + spreadConstant) / 2000
		num := new(big.Int).Add(big.NewInt(2000), spreadConstant)
		currentBidSize = mulDivRound(currentBidSize, num, big.NewInt(2000))
	}

	// Add vault ask orders to AMM prices
	for i := 0; i < 300; i++ {
		if currentAskPrice.Cmp(constants.MaxU256.ToBig()) >= 0 {
			break
		}
		size := currentAskSize
		if i == 0 {
			size = firstAskOrderSize
		}
		asks = append(asks, [2]*big.Float{
			formatUnits(currentAskPrice, constants.BigPows[18]),
			formatUnits(size, sizePrecision),
		})

		// Next ask price = currentPrice * (1000 + spreadConstant) / 1000
		num := new(big.Int).Add(big.NewInt(1000), spreadConstant)
		currentAskPrice = mulDivRound(currentAskPrice, num, big.NewInt(1000))

		// Next ask size = currentSize * 2000 / (2000 + spreadConstant)
		den := new(big.Int).Add(big.NewInt(2000), spreadConstant)
		currentAskSize = mulDivRound(currentAskSize, big.NewInt(2000), den)
	}
	return bids, asks
}

func formatUnits(val *big.Int, precision *big.Int) *big.Float {
	fVal := new(big.Float).SetInt(val)
	fScale := new(big.Float).SetInt(precision)
	return new(big.Float).Quo(fVal, fScale)
}

func mulDivRound(x, y, d *big.Int) *big.Int {
	num := new(big.Int).Mul(x, y)
	halfD := new(big.Int).Div(d, big.NewInt(2))
	num.Add(num, halfD)
	return num.Div(num, d)
}

func combinePrices(original, additional [][2]*big.Float) [][2]*big.Float {
	priceMap := make(map[string]*big.Float)
	all := append(original, additional...)
	for _, ps := range all {
		key := ps[0].Text('f', -1)
		if size, ok := priceMap[key]; ok {
			size.Add(size, ps[1])
		} else {
			priceMap[key] = new(big.Float).Set(ps[1])
		}
	}

	result := make([][2]*big.Float, 0, len(priceMap))
	for priceStr, size := range priceMap {
		price, _, _ := big.ParseFloat(priceStr, 10, 256, big.ToNearestEven)
		result = append(result, [2]*big.Float{price, size})
	}
	return result
}
