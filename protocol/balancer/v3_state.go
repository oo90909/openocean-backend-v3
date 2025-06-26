package balancer

import (
	"math/big"

	"backend.v3/abis/generated/balancer"
	"backend.v3/constants"
	"backend.v3/protocol"
	"github.com/ethereum/go-ethereum/accounts/abi"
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
	yieldingFee := conf.IsPoolInitialized && conf.AggregateYieldFeePercentage.Cmp(constants.BigZero) > 0 && !conf.IsPoolInRecoveryMode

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
				if yieldFee.Cmp(constants.BigZero) > 0 {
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

	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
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

	invariant := new(big.Int).Set(s.Invariant)
	newBalances[i] = new(big.Int).Add(newBalances[i], input)
	balance := s.balanceGivenInvariant(newBalances, invariant, j)

	output := new(big.Int).Sub(newBalances[j], balance)
	output = output.Sub(output, constants.BigOne)
	newBalances[j] = new(big.Int).Sub(newBalances[j], output)
	return output, newBalances
}

func (s *v3StableState) invariant(balances []*big.Int) *big.Int {
	sum := new(big.Int)
	for _, b := range balances {
		sum = sum.Add(sum, b)
	}
	if sum.Cmp(constants.BigZero) == 0 {
		return sum
	}

	n := big.NewInt(int64(len(balances)))
	n1 := new(big.Int).Add(n, constants.BigOne)
	prev := new(big.Int)
	invariant := new(big.Int).Set(sum)
	amp := new(big.Int).Mul(s.Amp, n)
	for i := 0; i < 255; i++ {
		dp := new(big.Int).Set(invariant)
		for _, b := range balances {
			dp = dp.Mul(dp, invariant).Quo(dp, new(big.Int).Mul(b, n))
		}
		prev.Set(invariant)
		invariant = divDown(
			mul(new(big.Int).Add(divDown(mul(amp, sum), ampPrecision), mul(dp, n)), invariant),
			new(big.Int).Add(
				divDown(mul(new(big.Int).Sub(amp, ampPrecision), invariant), ampPrecision),
				mul(n1, dp),
			),
		)
		if prev.Sub(prev, invariant).Abs(prev).Cmp(constants.BigOne) <= 0 {
			return invariant
		}
	}
	panic("invariant: not converge")
}

func (s *v3StableState) balanceGivenInvariant(balances []*big.Int, invariant *big.Int, idx int) *big.Int {
	n := big.NewInt(int64(len(balances)))
	amp := new(big.Int).Mul(s.Amp, n)
	sum := new(big.Int).Set(balances[0])
	pd := new(big.Int).Mul(balances[0], n)
	for i := 1; i < len(balances); i++ {
		pd = divDown(mul(mul(pd, balances[i]), n), invariant)
		sum = sum.Add(sum, balances[i])
	}
	sum = sum.Sub(sum, balances[idx])

	inv2 := mul(invariant, invariant)
	c := mul(divUp(mul(inv2, ampPrecision), mul(amp, pd)), balances[idx])
	b := sum.Add(sum, divDown(mul(invariant, ampPrecision), amp))

	prev := new(big.Int)
	balance := divUp(inv2.Add(inv2, c), new(big.Int).Add(invariant, b))
	for i := 0; i < 255; i++ {
		prev.Set(balance)
		balance = divUp(
			new(big.Int).Add(mul(balance, balance), c),
			new(big.Int).Add(mul(balance, constants.BigTwo), new(big.Int).Sub(b, invariant)),
		)

		if prev.Sub(prev, balance).Abs(prev).Cmp(constants.BigOne) <= 0 {
			return balance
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
		if imbalance.Cmp(constants.BigZero) != 0 && imbalance.Cmp(calculateImbalance(balances)) > 0 && imbalance.Cmp(s.SurgeThresholdPercentage) > 0 {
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
