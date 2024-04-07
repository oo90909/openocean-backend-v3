package mantis

import (
	"errors"
	"math/big"
	"slices"

	"backend.v3/abis/generated/mantis"
	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var (
	ONE = "10000000000000000"
	LN2 = "b17217f7d1cf79ac"
)

type lpState struct {
	Address            common.Address `json:"adr"`
	Decimals           uint8          `json:"d"`
	Aggregator         common.Address `json:"ag"`
	Asset              *big.Int       `json:"a"`
	Liability          *big.Int       `json:"l"`
	RiskProfile        *big.Int       `json:"r"`
	Price              *big.Int       `json:"p"`
	AggregatorDecimals uint8          `json:"ad"`
}

type mantisState struct {
	SwapAllowed bool       `json:"s"`
	BaseFee     *big.Int   `json:"b"`
	SlippageA   *big.Int   `json:"a"`
	SlippageK   *big.Int   `json:"k"`
	SlippageN   *big.Int   `json:"n"`
	LpRatio     *big.Int   `json:"l"`
	LpState     []*lpState `json:"ls"`
}

func (s *mantisState) compute(fromLp, toLp token.Token, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	fromLpState := s.LpState[slices.IndexFunc(s.LpState, func(v *lpState) bool { return v.Address.Cmp(fromLp.Address()) >= 0 })]
	toLpState := s.LpState[slices.IndexFunc(s.LpState, func(v *lpState) bool { return v.Address.Cmp(toLp.Address()) >= 0 })]
	adjustedToAmount := new(big.Int).Div(new(big.Int).Mul(input, constants.BigPows[toLpState.Decimals]), constants.BigPows[fromLpState.Decimals])
	oldFromLR := new(big.Int).Div(new(big.Int).Mul(fromLpState.Asset, constants.BigPows[18]), fromLpState.Liability)
	newFromLR := new(big.Int).Div(new(big.Int).Mul(new(big.Int).Add(fromLpState.Asset, input), constants.BigPows[18]), fromLpState.Liability)
	oldToLR := new(big.Int).Div(new(big.Int).Mul(toLpState.Asset, constants.BigPows[18]), toLpState.Liability)
	newToLR := new(big.Int).Div(new(big.Int).Mul(new(big.Int).Sub(toLpState.Asset, adjustedToAmount), constants.BigPows[18]), toLpState.Liability)
	swapSlippageFactor, err := s.getSwapSlippageFactor(oldFromLR, newFromLR, oldToLR, newToLR)
	if err != nil {
		return constants.BigZero
	}
	toAmount := new(big.Int).Div(new(big.Int).Mul(adjustedToAmount, swapSlippageFactor), constants.BigPows[18])
	if !s.checkRiskProfile(fromLp, toLp, toAmount) {
		return constants.BigZero
	}
	feeAmount := new(big.Int).Div(new(big.Int).Mul(toAmount, s.getSwapFeeRatio(s.getNetLiquidityRatio())), constants.BigPows[6])
	lpAmount := new(big.Int).Div(new(big.Int).Mul(toAmount, s.LpRatio), constants.BigPows[6])
	output = new(big.Int).Sub(new(big.Int).Sub(toAmount, feeAmount), lpAmount)
	return output
}

func (s *mantisState) getNetLiquidityRatio() *big.Int {
	zeroToken := token.NewPartialToken(0, common.HexToAddress("0x0000000000000000000000000000000000000000"), 0)
	totalAsset, totalLiability := s.getTotalAssetLiability(zeroToken, zeroToken, big.NewInt(0))
	if totalLiability.Cmp(constants.BigZero) == 0 {
		return constants.BigPows[18]
	}
	return new(big.Int).Div(
		new(big.Int).Mul(totalAsset, constants.BigPows[18]),
		totalLiability)
}

func (s *mantisState) getSwapSlippageFactor(oldFromLR *big.Int, newFromLR *big.Int, oldToLR *big.Int, newToLR *big.Int) (*big.Int, error) {
	negativeFromSlippage := big.NewInt(0)
	negativeToSlippage := big.NewInt(0)
	basisPoint := constants.BigPows[18]
	if newFromLR.Cmp(oldFromLR) > 0 {
		slo, oerr := s.getSlippage(oldFromLR)
		if oerr != nil {
			return nil, oerr
		}
		sln, nerr := s.getSlippage(newFromLR)
		if nerr != nil {
			return nil, nerr
		}
		negativeFromSlippage = new(big.Int).Div(
			new(big.Int).Mul(
				new(big.Int).Sub(slo, sln),
				basisPoint),
			new(big.Int).Sub(
				newFromLR,
				oldFromLR))
	}
	if oldToLR.Cmp(newToLR) > 0 {
		sln, nerr := s.getSlippage(newToLR)
		if nerr != nil {
			return nil, nerr
		}
		slo, oerr := s.getSlippage(oldToLR)
		if oerr != nil {
			return nil, oerr
		}
		negativeToSlippage = new(big.Int).Div(
			new(big.Int).Mul(
				new(big.Int).Sub(sln, slo),
				basisPoint),
			new(big.Int).Sub(
				oldToLR,
				newToLR))
	}
	toFactorSigned := new(big.Int).Sub(
		new(big.Int).Add(
			basisPoint,
			negativeFromSlippage),
		negativeToSlippage)
	if toFactorSigned.Cmp(new(big.Int).Mul(big.NewInt(2), constants.BigPows[18])) > 0 {
		toFactorSigned = new(big.Int).Mul(big.NewInt(2), constants.BigPows[18])
	} else if toFactorSigned.Cmp(big.NewInt(0)) < 0 {
		toFactorSigned = big.NewInt(0)
	}
	return toFactorSigned, nil
}

func (s *mantisState) getSlippage(lr *big.Int) (*big.Int, error) {
	if lr.Cmp(s.SlippageK) < 0 {
		neg, err := s.negativeExponential(
			new(big.Int).Mul(
				s.SlippageN,
				lr))
		if err != nil {
			return nil, err
		}
		return new(big.Int).Div(
			new(big.Int).Mul(
				s.SlippageA,
				neg),
			big.NewInt(10)), nil
	} else if lr.Cmp(new(big.Int).Mul(big.NewInt(2), s.SlippageK)) < 0 {
		a, aerr := s.negativeExponential(
			new(big.Int).Mul(
				s.SlippageN,
				new(big.Int).Sub(
					new(big.Int).Mul(
						big.NewInt(2),
						s.SlippageK),
					lr)))
		if aerr != nil {
			return nil, aerr
		}
		b, berr := s.negativeExponential(
			new(big.Int).Mul(
				s.SlippageN,
				s.SlippageK))
		if berr != nil {
			return nil, berr
		}
		c, cerr := s.negativeExponential(
			new(big.Int).Mul(
				s.SlippageN,
				lr))
		if cerr != nil {
			return nil, cerr
		}
		d := new(big.Int).Sub(b, c)
		diff := new(big.Int).Sub(a, new(big.Int).Mul(big.NewInt(2), d))
		return new(big.Int).Div(new(big.Int).Mul(s.SlippageA, diff), big.NewInt(10)), nil
	} else {
		a, aerr := s.positiveExponential(
			new(big.Int).Mul(
				s.SlippageN,
				new(big.Int).Sub(
					lr,
					new(big.Int).Mul(
						big.NewInt(2),
						s.SlippageK))))
		if aerr != nil {
			return nil, aerr
		}
		b, berr := s.negativeExponential(
			new(big.Int).Mul(
				s.SlippageN,
				s.SlippageK))
		if berr != nil {
			return nil, berr
		}
		c, cerr := s.negativeExponential(
			new(big.Int).Mul(
				s.SlippageN,
				lr))
		if cerr != nil {
			return nil, cerr
		}

		d := new(big.Int).Sub(b, c)
		diff := new(big.Int).Sub(a, new(big.Int).Mul(big.NewInt(2), d))
		return new(big.Int).Div(new(big.Int).Mul(s.SlippageA, diff), big.NewInt(10)), nil
	}
}

func (s *mantisState) positiveExponential(x *big.Int) (*big.Int, error) {
	bigOne := big.NewInt(0)
	bigOne.SetString(ONE, 16)
	y := new(big.Int).Div(new(big.Int).Mul(x, bigOne), constants.BigPows[18])
	exp, err := s.exp(y)
	if err != nil {
		return nil, err
	}
	return new(big.Int).Div(new(big.Int).Mul(exp, constants.BigPows[18]), bigOne), nil
}

func (s *mantisState) negativeExponential(x *big.Int) (*big.Int, error) {
	bigOne := big.NewInt(0)
	bigOne.SetString(ONE, 16)
	y := new(big.Int).Div(new(big.Int).Mul(new(big.Int).Mul(big.NewInt(-1), x), bigOne), constants.BigPows[18])
	exp, err := s.exp(y)
	if err != nil {
		return nil, err
	}
	return new(big.Int).Div(new(big.Int).Mul(exp, constants.BigPows[18]), bigOne), nil
}

func (s *mantisState) exp(x *big.Int) (*big.Int, error) {
	max := big.NewInt(0)
	max.SetString("2454971259878909886679", 10)
	min := big.NewInt(0)
	min.SetString("-818323753292969962227", 10)
	bigOne := big.NewInt(0)
	bigOne.SetString(ONE, 16)
	bigLN2 := big.NewInt(0)
	bigLN2.SetString(LN2, 16)
	if x.Cmp(max) > 0 {
		return nil, errors.New("PoolHelper: too large")
	}
	if x.Cmp(min) < 0 {
		return constants.BigZero, nil
	}
	x = s.MDiv(new(big.Int).Mul(x, bigOne), bigLN2)
	var shift, z *big.Int
	if x.Cmp(constants.BigZero) >= 0 {
		shift = new(big.Int).Div(x, bigOne)
		z = new(big.Int).Mod(x, bigOne)
	} else {
		shift = new(big.Int).Sub(s.MDiv(x, bigOne), big.NewInt(1))
		z = new(big.Int).Sub(bigOne, new(big.Int).Mod(new(big.Int).Mul(big.NewInt(-1), x), bigOne))
	}
	zpow := z
	result := bigOne

	pars := []string{
		"b17217f7d1cf79ab",
		"3d7f7bff058b1d50",
		"e35846b82505fc5",
		"276556df749cee5",
		"5761ff9e299cc4",
		"a184897c363c3",
		"ffe5fe2c4586",
		"162c0223a5c8",
		"1b5253d395e",
		"1e4cf5158b",
		"1e8cac735",
		"1c3bd650",
		"1816193",
		"131496",
		"e1b7",
		"9c7",
	}
	for _, par := range pars {
		bigPar := big.NewInt(0)
		bigPar.SetString(par, 16)
		result = new(big.Int).Add(result, new(big.Int).Div(new(big.Int).Mul(bigPar, zpow), bigOne))
		zpow = new(big.Int).Div(new(big.Int).Mul(zpow, z), bigOne)
	}
	if shift.Cmp(constants.BigZero) >= 0 {
		if result.Rsh(result, uint(new(big.Int).Sub(big.NewInt(256), shift).Int64())).Cmp(constants.BigZero) > 0 {
			return new(big.Int).Sub(new(big.Int).Exp(big.NewInt(2), big.NewInt(256), nil), big.NewInt(1)), nil
		}
		return result.Lsh(result, uint(shift.Int64())), nil
	}
	return result.Rsh(result, uint(new(big.Int).Mul(big.NewInt(-1), shift).Int64())), nil
}

func (s *mantisState) MDiv(x *big.Int, y *big.Int) *big.Int {
	if x.Sign() < 0 {
		a := new(big.Int).Div(new(big.Int).Abs(x), y)
		return a.Neg(a)
	} else {
		a := new(big.Int).Div(x, y)
		return a
	}
}

func (s *mantisState) checkRiskProfile(fromLp, toLp token.Token, amount *big.Int) bool {
	fromLpState := s.LpState[slices.IndexFunc(s.LpState, func(v *lpState) bool { return v.Address.Cmp(fromLp.Address()) >= 0 })]
	if fromLpState.RiskProfile.Cmp(constants.BigZero) == 0 {
		return true
	}
	totalAsset, totalLiability := s.getTotalAssetLiability(fromLp, toLp, amount)
	if totalLiability.Cmp(constants.BigZero) == 0 {
		return true
	} else {
		risk := new(big.Int).Div(
			new(big.Int).Mul(totalAsset, constants.BigPows[18]),
			totalLiability)
		return risk.Cmp(fromLpState.RiskProfile) >= 0
	}
}

func (s *mantisState) getTotalAssetLiability(fromLp, toLp token.Token, amount *big.Int) (*big.Int, *big.Int) {
	totalAsset := big.NewInt(0)
	totalLiability := big.NewInt(0)
	for _, state := range s.LpState {
		if fromLp.Address() != state.Address {
			lp := state
			price := s.getTokenOraclePrice(lp)
			lpAsset := lp.Asset
			if state.Address == toLp.Address() {
				lpAsset = lpAsset.Sub(lpAsset, amount)
			}
			totalAsset = totalAsset.Add(
				totalAsset,
				new(big.Int).Div(
					new(big.Int).Mul(lpAsset, price),
					constants.BigPows[lp.Decimals]))
			totalLiability = totalLiability.Add(
				totalLiability,
				new(big.Int).Div(
					new(big.Int).Mul(lp.Liability, price),
					constants.BigPows[lp.Decimals]))
		}
	}
	return totalAsset, totalLiability
}

func (s *mantisState) getTokenOraclePrice(lp *lpState) *big.Int {
	return new(big.Int).Div(
		new(big.Int).Mul(lp.Price, constants.BigPows[18]),
		constants.BigPows[lp.AggregatorDecimals])
}

func (s *mantisState) getSwapFeeRatio(nlr *big.Int) *big.Int {
	swapFee := s.BaseFee
	min := big.NewInt(0)
	min.SetString("960000000000000000", 10)
	if nlr.Cmp(min) < 0 {
		swapFee = new(big.Int).Mul(big.NewInt(4), s.BaseFee)
	} else if nlr.Cmp(constants.BigPows[18]) < 0 {
		swapFee = new(big.Int).Mul(big.NewInt(2), s.BaseFee)
	}
	return new(big.Int).Sub(swapFee, s.LpRatio)
}

// event handlers
func (s *mantisState) onBaseFeeUpdated(event *mantis.MantisPoolBaseFeeUpdated) (*mantisState, error) {
	return &mantisState{
		SwapAllowed: s.SwapAllowed,
		BaseFee:     event.BaseFee,
		SlippageA:   s.SlippageA,
		SlippageK:   s.SlippageK,
		SlippageN:   s.SlippageN,
		LpRatio:     s.LpRatio,
		LpState:     s.LpState,
	}, nil
}

func (s *mantisState) onLPRatioUpdated(event *mantis.MantisPoolLPRatioUpdated) (*mantisState, error) {
	return &mantisState{
		SwapAllowed: s.SwapAllowed,
		BaseFee:     s.BaseFee,
		SlippageA:   s.SlippageA,
		SlippageK:   s.SlippageK,
		SlippageN:   s.SlippageN,
		LpRatio:     event.LpRatio,
		LpState:     s.LpState,
	}, nil
}

func (s *mantisState) onRiskUpdated(event *mantis.MantisPoolRiskUpdated) (*mantisState, error) {
	state := &mantisState{
		SwapAllowed: s.SwapAllowed,
		BaseFee:     s.BaseFee,
		SlippageA:   s.SlippageA,
		SlippageK:   s.SlippageK,
		SlippageN:   s.SlippageN,
		LpRatio:     s.LpRatio,
		LpState:     s.LpState,
	}
	for _, sa := range state.LpState {
		if sa.Address == event.Token {
			sa.RiskProfile = event.Risk
		}
	}
	return state, nil
}

func (s *mantisState) onAssetUpdated(address common.Address, event *mantis.MantisLPAssetUpdated) (*mantisState, error) {
	state := &mantisState{
		SwapAllowed: s.SwapAllowed,
		BaseFee:     s.BaseFee,
		SlippageA:   s.SlippageA,
		SlippageK:   s.SlippageK,
		SlippageN:   s.SlippageN,
		LpRatio:     s.LpRatio,
		LpState:     s.LpState,
	}
	for _, sa := range state.LpState {
		if sa.Address == address {
			sa.Asset = event.NewAmount
		}
	}
	return state, nil
}

func (s *mantisState) onLiabilityUpdated(address common.Address, event *mantis.MantisLPLiabilityUpdated) (*mantisState, error) {
	state := &mantisState{
		SwapAllowed: s.SwapAllowed,
		BaseFee:     s.BaseFee,
		SlippageA:   s.SlippageA,
		SlippageK:   s.SlippageK,
		SlippageN:   s.SlippageN,
		LpRatio:     s.LpRatio,
		LpState:     s.LpState,
	}
	for _, sa := range state.LpState {
		if sa.Address == address {
			sa.Liability = event.NewAmount
		}
	}
	return state, nil
}

func (s *mantisState) onAnswerUpdated(address common.Address, event *mantis.MantisAggregatorAnswerUpdated) (*mantisState, error) {
	state := &mantisState{
		SwapAllowed: s.SwapAllowed,
		BaseFee:     s.BaseFee,
		SlippageA:   s.SlippageA,
		SlippageK:   s.SlippageK,
		SlippageN:   s.SlippageN,
		LpRatio:     s.LpRatio,
		LpState:     s.LpState,
	}
	for _, sa := range state.LpState {
		if sa.Aggregator == address {
			sa.Price = event.Current
		}
	}
	return state, nil
}
