package mantis

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

type assetState struct {
	Decimals           uint8    `json:"d"`
	Asset              *big.Int `json:"a"`
	Liability          *big.Int `json:"l"`
	RiskProfile        *big.Int `json:"rp"`
	Price              *big.Int `json:"p"`
	AggregatorDecimals uint8    `json:"ad"`
}

func (s *assetState) liquidityRatio(delta *big.Int) *big.Int {
	r := new(big.Int).Add(s.Asset, delta)
	return r.Mul(r, constants.BigPows[18]).Quo(r, s.Liability)
}

func (s *assetState) setPrice(price *big.Int) {
	s.Price = mulDiv(price, constants.BigPows[18], constants.BigPows[s.AggregatorDecimals])
}

type mantisState struct {
	SwapAllowed bool          `json:"s"`
	BaseFee     *big.Int      `json:"bf"`
	SlippageA   *big.Int      `json:"sa"`
	SlippageK   *big.Int      `json:"sk"`
	SlippageN   *big.Int      `json:"sn"`
	LpRatio     *big.Int      `json:"lr"`
	Assets      []*assetState `json:"a"`
}

func (s *mantisState) clone() *mantisState {
	assets := make([]*assetState, len(s.Assets))
	for i, a := range s.Assets {
		assets[i] = &assetState{
			Decimals:           a.Decimals,
			Asset:              a.Asset,
			Liability:          a.Liability,
			RiskProfile:        a.RiskProfile,
			Price:              a.Price,
			AggregatorDecimals: a.AggregatorDecimals,
		}
	}
	return &mantisState{
		SwapAllowed: s.SwapAllowed,
		BaseFee:     s.BaseFee,
		SlippageA:   s.SlippageA,
		SlippageK:   s.SlippageK,
		SlippageN:   s.SlippageN,
		LpRatio:     s.LpRatio,
		Assets:      assets,
	}
}

func (s *mantisState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	from := s.Assets[i]
	to := s.Assets[j]

	adjusted := mulDiv(input, constants.BigPows[to.Decimals], constants.BigPows[from.Decimals])
	if to.Asset.Cmp(adjusted) < 0 {
		return constants.BigZero
	}

	output = s.swapSlippageFactor(
		from.liquidityRatio(constants.BigZero),
		from.liquidityRatio(input),
		to.liquidityRatio(constants.BigZero),
		to.liquidityRatio(new(big.Int).Neg(adjusted)),
	)
	output = output.Mul(adjusted, output).Div(output, constants.BigPows[18])
	if !s.checkRiskProfile(i, j, output) {
		return constants.BigZero
	}

	fee := mulDiv(output, s.swapFeeRatio(constants.BigPows[18]), constants.BigPows[6])
	output = output.Sub(output, fee.Add(fee, mulDiv(output, s.LpRatio, constants.BigPows[6])))
	return
}

func (s *mantisState) slippage(lr *big.Int) *big.Int {
	return slippage(lr, s.SlippageA, s.SlippageN, s.SlippageK)
}

func (s *mantisState) swapSlippageFactor(oldFromLR, newFromLR, oldToLR, newToLR *big.Int) *big.Int {
	fs := new(big.Int)
	ts := new(big.Int)
	basisPoint := new(big.Int).Set(constants.BigPows[18])

	if newFromLR.Cmp(oldFromLR) > 0 {
		fs = fs.Sub(s.slippage(oldFromLR), s.slippage(newFromLR)).Mul(fs, basisPoint).Quo(fs, new(big.Int).Sub(newFromLR, oldFromLR))
	}
	if oldToLR.Cmp(newToLR) > 0 {
		ts = ts.Sub(s.slippage(newToLR), s.slippage(oldToLR)).Mul(ts, basisPoint).Quo(ts, new(big.Int).Sub(oldToLR, newToLR))
	}

	factor := basisPoint.Add(basisPoint, fs).Sub(basisPoint, ts)
	return math.BigMax(math.BigMin(factor, new(big.Int).Mul(constants.BigTwo, constants.BigPows[18])), new(big.Int))
}

func (s *mantisState) checkRiskProfile(from, to int, amount *big.Int) bool {
	risk := s.Assets[from].RiskProfile
	if risk.Cmp(constants.BigZero) == 0 {
		return true
	}
	totalAsset, totalLiability := s.totalAssetLiability(from, to, amount)
	if totalLiability.Cmp(constants.BigZero) == 0 {
		return true
	}
	return mulDiv(totalAsset, constants.BigPows[18], totalLiability).Cmp(risk) >= 0
}

func (s *mantisState) totalAssetLiability(from, to int, amount *big.Int) (*big.Int, *big.Int) {
	totalAsset := new(big.Int)
	totalLiability := new(big.Int)
	for i, a := range s.Assets {
		if i != from {
			price := a.Price
			asset := new(big.Int).Set(a.Asset)
			if i == to {
				asset = asset.Sub(asset, amount)
			}
			totalAsset = totalAsset.Add(totalAsset, mulDiv(asset, price, constants.BigPows[a.Decimals]))
			totalLiability = totalLiability.Add(totalLiability, mulDiv(a.Liability, price, constants.BigPows[a.Decimals]))
		}
	}
	return totalAsset, totalLiability
}

func (s *mantisState) swapFeeRatio(nlr *big.Int) *big.Int {
	fee := new(big.Int)
	if nlr.Cmp(minNlr) < 0 {
		fee = fee.Mul(big.NewInt(4), s.BaseFee)
	} else if nlr.Cmp(constants.BigPows[18]) < 0 {
		fee = fee.Mul(constants.BigTwo, s.BaseFee)
	} else {
		fee.Set(s.BaseFee)
	}
	return fee.Sub(fee, s.LpRatio)
}
