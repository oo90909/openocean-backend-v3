package balancer

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/constants"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/holiman/uint256"
)

type v3RawState struct {
	config           balancer.PoolConfig
	tokenInfo        []balancer.TokenInfo
	balancesRaw      []*big.Int
	lastBalancesLive []*big.Int
	scalingFactors   []*big.Int
	rates            []*big.Int
}

type v3State struct {
	Balances       []*big.Int
	SwapFee        *big.Int
	Rates          []*big.Int
	Paused         bool
	ScalingFactors []*big.Int
}

func buildV3RawState(raws []any) (raw v3RawState) {
	abi.ConvertType(raws[0], &raw.config)
	abi.ConvertType(raws[1].([]any)[1], &raw.tokenInfo)
	raw.balancesRaw = raws[1].([]any)[2].([]*big.Int)
	raw.lastBalancesLive = raws[1].([]any)[3].([]*big.Int)
	raw.scalingFactors = raws[2].([]any)[0].([]*big.Int)
	raw.rates = raws[2].([]any)[1].([]*big.Int)
	return
}

func buildV3State(raws []any) (s v3State) {
	raw := buildV3RawState(raws)
	conf := raw.config
	yieldingFee := conf.IsPoolInitialized && conf.AggregateYieldFeePercentage.Sign() > 0 && !conf.IsPoolInRecoveryMode

	balances := make([]*big.Int, len(raw.tokenInfo))
	for i := range raw.tokenInfo {
		balance := new(big.Int).Mul(raw.balancesRaw[i], raw.scalingFactors[i])
		if raw.tokenInfo[i].PaysYieldFees && raw.tokenInfo[i].TokenType == 1 {
			// calculate the yield fee, now the balance is currentLiveBalance
			if balanceLive := mulDown(balance, raw.rates[i]); yieldingFee && balanceLive.Cmp(raw.lastBalancesLive[i]) > 0 {
				yieldFee := computeYieldFee(
					new(big.Int).Sub(balanceLive, raw.lastBalancesLive[i]),
					raw.config.AggregateYieldFeePercentage,
					raw.scalingFactors[i],
					raw.rates[i],
				)
				if yieldFee.Sign() > 0 {
					balance = new(big.Int).Mul(new(big.Int).Sub(raw.balancesRaw[i], yieldFee), raw.scalingFactors[i])
				}
			}
		}
		balances[i] = balance
	}

	s.Balances = balances
	s.SwapFee = conf.StaticSwapFeePercentage
	s.Rates = raw.rates
	s.Paused = conf.IsPoolPaused
	s.ScalingFactors = raw.scalingFactors
	return
}

func computeYieldFee(delta, percentage, scalingFactor, rate *big.Int) *big.Int {
	delta = mulUp(delta, percentage)
	return divDownFixed(delta, new(big.Int).Mul(scalingFactor, rate))
}

type v3GyroEState struct {
	gyroEState

	Paused         bool                     `json:"ps"`
	ScalingFactors []*big.Int               `json:"sl"`
	Erc4626States  []*protocol.Erc4626State `json:"erc4626"`
}

func (s *v3GyroEState) compute(i, j int, input *big.Int) *big.Int {
	return s.gyroEState.compute(i, j, input, s.ScalingFactors)
}

type v3Gyro2State struct {
	gyro2State

	Paused         bool                     `json:"ps"`
	ScalingFactors []*big.Int               `json:"sl"`
	Erc4626States  []*protocol.Erc4626State `json:"erc4626"`
}

func (s *v3Gyro2State) compute(i, j int, input *big.Int) *big.Int {
	return s.gyro2State.compute(i, j, input, s.ScalingFactors)
}

type v3StableState struct {
	Balances       []*big.Int               `json:"bals"`
	Amp            *big.Int                 `json:"amp"`
	SwapFee        *big.Int                 `json:"fee"`
	Rates          []*big.Int               `json:"rates"`
	Paused         bool                     `json:"ps"`
	ScalingFactors []*big.Int               `json:"sl"`
	Erc4626States  []*protocol.Erc4626State `json:"erc4626"`
	Invariant      *big.Int                 `json:"inv"`
}

func (s *v3StableState) ensureInvariant() {
	defer func() {
		if r := recover(); r != nil {
			s.Invariant = constants.BigZero
		}
	}()

	balances := make([]*abis.Uint256, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDownU256(uint256.MustFromBig(b), uint256.MustFromBig(s.Rates[k]))
	}
	s.Invariant = s.invariant(balances)
}

func (s *v3StableState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	input = new(big.Int).Mul(input, s.ScalingFactors[i])
	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	input = mulDown(input, s.Rates[i])

	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	output, _ = s.computeWithBalances(i, j, input, balances)
	output = divDownFixed(output, new(big.Int).Mul(s.ScalingFactors[j], s.Rates[j]))
	return
}

func (s *v3StableState) computeWithBalances(i, j int, input *big.Int, balances []*big.Int) (*big.Int, []*big.Int) {
	newBalances := make([]*big.Int, len(balances))
	copy(newBalances, balances)

	newBalances[i] = new(big.Int).Add(newBalances[i], input)
	balance := s.balanceGivenInvariant(slices.Map(newBalances, func(i int, b *big.Int) *abis.Uint256 {
		return uint256.MustFromBig(b)
	}), uint256.MustFromBig(s.Invariant), j)

	output := new(big.Int).Sub(newBalances[j], balance)
	output = output.Sub(output, constants.BigOne)
	newBalances[j] = newBalances[j].Sub(newBalances[j], output)
	return output, newBalances
}

func (s *v3StableState) invariant(balances []*abis.Uint256) *big.Int {
	sum := new(abis.Uint256)
	for _, b := range balances {
		sum = sum.Add(sum, b)
	}
	if sum.Sign() == 0 {
		return sum.ToBig()
	}

	n := uint256.NewInt(uint64(len(balances)))
	n1 := new(abis.Uint256).AddUint64(n, 1)
	prev := new(abis.Uint256)
	invariant := sum.Clone()
	amp := new(abis.Uint256).Mul(uint256.MustFromBig(s.Amp), n)
	dp := new(abis.Uint256)
	t := new(abis.Uint256)
	tn := new(abis.Uint256)
	td := new(abis.Uint256)
	for range 255 {
		dp.Set(invariant)
		for _, b := range balances {
			dp = dp.Mul(dp, invariant).Div(dp, t.Mul(b, n))
		}
		prev.Set(invariant)
		invariant = invariant.Div(
			mulU256(t.Add(t.Div(mulU256(amp, sum, tn), ampPrecision), mulU256(dp, n, tn)), invariant, tn),
			t.Add(
				t.Div(mulU256(t.Sub(amp, ampPrecision), invariant, td), ampPrecision),
				mulU256(n1, dp, td),
			),
		)
		if invariant.Gt(prev) {
			if t.Sub(invariant, prev).Cmp(constants.U256One) <= 0 {
				return invariant.ToBig()
			}
		} else if t.Sub(prev, invariant).Cmp(constants.U256One) <= 0 {
			return invariant.ToBig()
		}
	}
	panic("invariant: not converge")
}

func (s *v3StableState) balanceGivenInvariant(balances []*abis.Uint256, invariant *abis.Uint256, idx int) *big.Int {
	n := uint256.NewInt(uint64(len(balances)))
	amp := new(abis.Uint256).Mul(uint256.MustFromBig(s.Amp), n)
	sum := new(abis.Uint256).Set(balances[0])
	pd := new(abis.Uint256).Mul(balances[0], n)
	t := new(abis.Uint256)
	for i := 1; i < len(balances); i++ {
		pd = pd.Div(mulU256(mulU256(pd, balances[i], t), n, t), invariant)
		sum = sum.Add(sum, balances[i])
	}
	sum = sum.Sub(sum, balances[idx])

	inv2 := mulU256(invariant, invariant, nil)
	c := mulU256(divUpU256(mulU256(inv2, ampPrecision, nil), mulU256(amp, pd, nil), t), balances[idx], nil)
	b := sum.Add(sum, t.Div(mulU256(invariant, ampPrecision, t), amp))

	prev := new(abis.Uint256)
	balance := divUpU256(inv2.Add(inv2, c), t.Add(invariant, b), nil)
	tn := new(abis.Uint256)
	td := new(abis.Uint256)
	for range 255 {
		prev.Set(balance)
		balance = divUpU256(
			tn.Add(mulU256(balance, balance, tn), c),
			td.Add(mulU256(balance, constants.U256Two, td), t.Sub(b, invariant)),
			balance,
		)

		if balance.Gt(prev) {
			if t.Sub(balance, prev).Cmp(constants.U256One) <= 0 {
				return balance.ToBig()
			}
		} else if t.Sub(prev, balance).Cmp(constants.U256One) <= 0 {
			return balance.ToBig()
		}
	}
	panic("balanceGivenInvariant: not converge")
}

type v3WeightedState struct {
	Balances       []*big.Int               `json:"bals"`
	Weights        []*big.Int               `json:"ws"`
	SwapFee        *big.Int                 `json:"fee"`
	Rates          []*big.Int               `json:"rates"`
	Paused         bool                     `json:"ps"`
	ScalingFactors []*big.Int               `json:"sl"`
	Erc4626States  []*protocol.Erc4626State `json:"erc4626"`
}

func (s *v3WeightedState) ensure() *v3WeightedState {
	for i := range s.Balances {
		s.Balances[i] = mulDown(s.Balances[i], s.Rates[i])
	}
	return s
}

func (s *v3WeightedState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	input = mulDown(new(big.Int).Mul(input, s.ScalingFactors[i]), s.Rates[i])
	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	in := s.Balances[i]
	if input.Cmp(mulDown(in, maxInRatio)) > 0 {
		return constants.BigZero
	}
	exponent := divDownFixed(s.Weights[i], s.Weights[j])
	denominator := new(big.Int).Add(in, input)
	base := divUpFixed(in, denominator)
	power := powUpFixed(base, exponent)
	output = divDownFixed(mulDown(s.Balances[j], complement(power)), new(big.Int).Mul(s.ScalingFactors[j], s.Rates[j]))
	return
}

type v3StableSurgeState struct {
	v3StableState

	SurgeThresholdPercentage *big.Int `json:"stp"`
	MaxSurgeFeePercentage    *big.Int `json:"msfp"`
}

func (s *v3StableSurgeState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	state := &v3StableState{
		Balances:       s.Balances,
		Amp:            s.Amp,
		SwapFee:        s.SwapFee,
		Rates:          s.Rates,
		Paused:         s.Paused,
		ScalingFactors: s.ScalingFactors,
		Invariant:      s.Invariant,
	}
	if s.MaxSurgeFeePercentage.Cmp(s.SwapFee) >= 0 {
		_, newBalances := s.computeWithBalances(i, j, mulDown(new(big.Int).Mul(input, s.ScalingFactors[i]), s.Rates[i]), balances)
		imbalance := calculateImbalance(newBalances)
		if imbalance.Sign() != 0 && imbalance.Cmp(calculateImbalance(balances)) > 0 && imbalance.Cmp(s.SurgeThresholdPercentage) > 0 {
			state.SwapFee = new(big.Int).Add(
				s.SwapFee,
				mulDown(
					new(big.Int).Sub(s.MaxSurgeFeePercentage, s.SwapFee),
					divDownFixed(
						imbalance.Sub(imbalance, s.SurgeThresholdPercentage),
						complement(s.SurgeThresholdPercentage),
					),
				),
			)
		}
	}
	return state.compute(i, j, input)
}

type v3ReClammState struct {
	Balances        []*big.Int               `json:"bals,omitempty"`
	VirtualBalances []*big.Int               `json:"vbals,omitempty"` // computed instead of using last values
	SwapFee         *big.Int                 `json:"fee,omitempty"`
	Rates           []*big.Int               `json:"rates,omitempty"`
	Paused          bool                     `json:"ps,omitempty"`
	ScalingFactors  []*big.Int               `json:"sl,omitempty"`
	Erc4626States   []*protocol.Erc4626State `json:"erc4626,omitempty"`
	Invalid         bool                     `json:"inv,omitempty"`
}

func (s *v3ReClammState) ensure(dynamic balancer.ReClammPoolDynamicData) *v3ReClammState {
	for i := range s.Balances {
		s.Balances[i] = mulDown(s.Balances[i], s.Rates[i])
	}
	// compute the virutal balances
	s.VirtualBalances = make([]*big.Int, len(dynamic.LastVirtualBalances))
	copy(s.VirtualBalances, dynamic.LastVirtualBalances)
	currentTime := uint32(time.Now().Unix())
	lastTime := uint32(dynamic.LastTimestamp.Uint64())
	if lastTime == currentTime {
		// not quite possible
		return s
	}

	currentFourthRootPriceRatio := computeFourthRootPriceRatio(
		currentTime,
		dynamic.PriceRatioUpdateStartTime,
		dynamic.PriceRatioUpdateEndTime,
		uint256.MustFromBig(dynamic.StartFourthRootPriceRatio),
		uint256.MustFromBig(dynamic.EndFourthRootPriceRatio),
	)
	balances := slices.Map(s.Balances, func(i int, b *big.Int) *abis.Uint256 {
		return uint256.MustFromBig(b)
	})
	currentVirtualBalanceA := uint256.MustFromBig(dynamic.LastVirtualBalances[0])
	currentVirtualBalanceB := uint256.MustFromBig(dynamic.LastVirtualBalances[1])
	if currentTime > dynamic.PriceRatioUpdateStartTime && lastTime < dynamic.PriceRatioUpdateEndTime {
		s.VirtualBalances = computeVirtualBalancesUpdatingPriceRatio(
			balances,
			currentFourthRootPriceRatio,
			currentVirtualBalanceA,
			currentVirtualBalanceB,
		)
		return s
	}

	centeredness, above := computeCenteredness(balances, currentVirtualBalanceA, currentVirtualBalanceB)
	if centeredness.ToBig().Cmp(dynamic.CenterednessMargin) < 0 {
		s.VirtualBalances = computeVirtualBalancesUpdatingPriceRange(
			balances,
			currentVirtualBalanceA,
			currentVirtualBalanceB,
			uint256.MustFromBig(dynamic.DailyPriceShiftBase),
			above,
			currentTime,
			lastTime,
		)
	}
	return s
}

func (s *v3ReClammState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	input = new(big.Int).Mul(input, s.ScalingFactors[i])
	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	input = mulDown(input, s.Rates[i])

	var virtualBalanceIn, virtualBalanceOut *big.Int
	if i == 0 {
		virtualBalanceIn, virtualBalanceOut = s.VirtualBalances[0], s.VirtualBalances[1]
	} else {
		virtualBalanceIn, virtualBalanceOut = s.VirtualBalances[1], s.VirtualBalances[0]
	}

	output = new(big.Int).Add(s.Balances[j], virtualBalanceOut)
	output = output.Mul(output, input).Div(output, fee.Add(s.Balances[i], virtualBalanceIn).Add(fee, input))
	if output.Cmp(s.Balances[j]) > 0 {
		return constants.BigZero
	}
	output = divDownFixed(output, new(big.Int).Mul(s.ScalingFactors[j], s.Rates[j]))
	return
}
