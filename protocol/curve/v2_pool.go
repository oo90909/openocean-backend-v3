package curve

import (
	"encoding/json"
	"math/big"
	goslices "slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/curve"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type curveV2Protocol struct {
	protocol.BaseStatefulProtocol[curveV2State]

	tokens []token.Token
	config V2Config
}

func (p *curveV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &curveV2State{
		InitialAGamma:     raws[0].(*big.Int),
		InitialAGammaTime: raws[1].(*big.Int),
		FutureAGamma:      raws[2].(*big.Int),
		FuturaAGammaTime:  raws[3].(*big.Int),
		FeeGamma:          raws[4].(*big.Int),
		MidFee:            raws[5].(*big.Int),
		OutFee:            raws[6].(*big.Int),
		D:                 raws[7].(*big.Int),
		TokenSupply:       raws[8].(*big.Int),
		Constants:         newV2Constants(p.tokens, p.config.Constants),
		//LastPricesTimestamp: raws[9].(*big.Int),
		XcpProfit:          raws[9].(*big.Int),
		VirtualPrice:       raws[10].(*big.Int),
		AllowedExtraProfit: raws[11].(*big.Int),
		AdjustmentStep:     raws[12].(*big.Int),
	}
	n := len(p.tokens)
	state.Balances = make([]*big.Int, n)
	for i := range p.tokens {
		state.Balances[i] = raws[i+13].(*big.Int)
	}
	state.Prices = make([]curveV2Price, n-1)
	for i := 0; i < n-1; i++ {
		state.Prices[i].Scale = raws[13+n+i*3].(*big.Int)
		state.Prices[i].Oracle = raws[14+n+i*3].(*big.Int)
		state.Prices[i].Last = raws[15+n+i*3].(*big.Int)
	}
	if p.config.PoolToken == constants.ZeroAddress {
		state.Token = raws[len(raws)-1].(common.Address)
	} else {
		state.Token = p.config.PoolToken
	}
	return state
}

func (p *curveV2Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("initial_A_gamma"),
		mc.Call("initial_A_gamma_time"),
		mc.Call("future_A_gamma"),
		mc.Call("future_A_gamma_time"),
		mc.Call("fee_gamma"),
		mc.Call("mid_fee"),
		mc.Call("out_fee"),
		mc.Call("D"),
		multicall.NewContract(p.config.PoolToken, abis.Erc20Abi).Call("totalSupply"),
		//mc.Call("last_prices_timestamp"),
		mc.Call("xcp_profit"),
		mc.Call("virtual_price"),
		mc.Call("allowed_extra_profit"),
		mc.Call("adjustment_step"),
	}
	for i := range p.tokens {
		calls = append(calls, mc.Call("balances", big.NewInt(int64(i))))
	}
	for i := 0; i < len(p.tokens)-1; i++ {
		if len(p.tokens) > 2 {
			k := big.NewInt(int64(i))
			calls = append(calls, mc.Call("price_scale0", k), mc.Call("price_oracle0", k), mc.Call("last_prices0", k))
		} else {
			calls = append(calls, mc.Call("price_scale"), mc.Call("price_oracle"), mc.Call("last_prices"))
		}
	}
	if p.config.PoolToken == constants.ZeroAddress {
		calls = append(calls, mc.Call("token"))
	}
	return calls
}

func (p *curveV2Protocol) Preflight() bool {
	if p.config.PoolToken != constants.ZeroAddress {
		return false
	}
	state := p.StaleState()
	if state != nil {
		p.config.PoolToken = state.Token
		return false
	}
	return true
}

func (p *curveV2Protocol) SetPreflight(raw any, blockNumber uint64) {
	p.config.PoolToken = raw.([]any)[0].(common.Address)
}

func (p *curveV2Protocol) PreflightCalls() []*multicall.ContractCall {
	return []*multicall.ContractCall{multicall.NewContract(p.Address(), p.Abi).Call("token")}
}

func (p *curveV2Protocol) Supports(t token.Token) bool {
	return goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *curveV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Killed {
		return nil
	}

	i := goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	var gas *big.Int
	if p.config.Gas > 0 {
		gas = new(big.Int).SetUint64(p.config.Gas)
	} else {
		gas = big.NewInt(300_000) // TODO gas price
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.getDy(i, j, input), gas, nil
	}
}

func (p *curveV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	i := goslices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(from) })
	j := goslices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(to) })

	var data []byte
	if p.Name() == string(name.EllipsisV2) {
		if slices.Some(p.tokens, func(_ int, e token.Token) bool { return e.Native() }) {
			data, _ = p.Abi.Pack("exchange2", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero, true)
		} else {
			data, _ = p.Abi.Pack("exchange1", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)
		}
	} else {
		if slices.Some(p.tokens, func(_ int, e token.Token) bool { return e.Native() }) {
			data, _ = p.Abi.Pack("exchange0", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero, true)
		} else {
			data, _ = p.Abi.Pack("exchange", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)
		}
	}
	var call openocean.IOpenOceanCallerCallDescription
	if from.Native() {
		call = b.BuildCallWithTargetAndValue(data, p.Address(), amount)
	} else {
		call = b.BuildCallWithTarget(data, p.Address())
	}
	bias := big.NewInt(4 + 32 + 32)

	if from.Native() {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (p *curveV2Protocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		s := state.(*curveV2State)
		s.Constants = newV2Constants(p.tokens, p.config.Constants)
		p.config.PoolToken = s.Token
	}
	return state, blockNumber, err
}

func (p *curveV2Protocol) processLog(s *curveV2State, log *types.Log, header *types.Header) (*curveV2State, error) {
	defer func() {
		if r := recover(); r != nil {
			data, _ := json.Marshal(s)
			p.Logger.
				Debug().
				Uint64("block", log.BlockNumber).
				Stringer("hash", log.TxHash).
				Stringer("log", log.Topics[0]).
				Bytes("state", data).
				Msgf("%s", r)
			panic(r)
		}
	}()

	switch log.Topics[0] {
	case p.Abi.Events["NewParameters"].ID:
		event := new(curve.CurveV2PoolNewParameters)
		if err := state.Unpack(event, "NewParameters", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.FeeGamma = event.FeeGamma
		c.MidFee = event.MidFee
		c.OutFee = event.OutFee
		c.AllowedExtraProfit = event.AllowedExtraProfit
		c.AdjustmentStep = event.AdjustmentStep
		return c, nil

	case p.Abi.Events["NewParameters0"].ID:
		event := new(curve.CurveV2PoolNewParameters0)
		if err := state.Unpack(event, "NewParameters0", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.FeeGamma = event.FeeGamma
		c.MidFee = event.MidFee
		c.OutFee = event.OutFee
		c.AllowedExtraProfit = event.AllowedExtraProfit
		c.AdjustmentStep = event.AdjustmentStep
		return c, nil

	case p.Abi.Events["RampAgamma"].ID:
		event := new(curve.CurveV2PoolRampAgamma)
		if err := state.Unpack(event, "RampAgamma", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.InitialAGamma = new(big.Int).Or(new(big.Int).Lsh(event.InitialA, 128), event.InitialGamma)
		c.InitialAGammaTime = event.InitialTime
		c.FutureAGamma = new(big.Int).Or(new(big.Int).Lsh(event.FutureA, 128), event.FutureGamma)
		c.FuturaAGammaTime = event.FutureTime
		return c, nil

	case p.Abi.Events["StopRampA"].ID:
		event := new(curve.CurveV2PoolStopRampA)
		if err := state.Unpack(event, "StopRampA", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		aGamma := new(big.Int).Or(new(big.Int).Lsh(event.CurrentA, 128), event.CurrentGamma)
		c.InitialAGamma = aGamma
		c.InitialAGammaTime = event.Time
		c.FutureAGamma = aGamma
		c.FuturaAGammaTime = event.Time
		return c, nil

	// case p.Abi.Events["AddLiquidity"].ID:
	// 	event := new(curve.CurveV2PoolAddLiquidity)
	// 	if err := state.Unpack(event, "AddLiquidity", p.Abi, log); err != nil {
	// 		return nil, err
	// 	}
	// 	c := s.clone()
	// 	err := c.addLiquidity(event.TokenAmounts[:], event.TokenSupply, new(big.Int).SetUint64(header.Time))
	// 	return c, err
	// case p.Abi.Events["AddLiquidity0"].ID:
	// 	event := new(curve.CurveV2PoolAddLiquidity0)
	// 	if err := state.Unpack(event, "AddLiquidity0", p.Abi, log); err != nil {
	// 		return nil, err
	// 	}
	// 	c := s.clone()
	// 	err := c.addLiquidity(event.TokenAmounts[:], event.TokenSupply, new(big.Int).SetUint64(header.Time))
	// 	return c, err

	case p.Abi.Events["RemoveLiquidity"].ID:
		event := new(curve.CurveV2PoolRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
		return c, nil
	case p.Abi.Events["RemoveLiquidity0"].ID:
		event := new(curve.CurveV2PoolRemoveLiquidity0)
		if err := state.Unpack(event, "RemoveLiquidity0", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
		return c, nil

	// case p.Abi.Events["RemoveLiquidityOne"].ID:
	// 	event := new(curve.CurveV2PoolRemoveLiquidityOne)
	// 	if err := state.Unpack(event, "RemoveLiquidityOne", p.Abi, log); err != nil {
	// 		return nil, err
	// 	}
	// 	c := s.clone()
	// 	c.removeLiquidityOne(event.TokenAmount, int(event.CoinIndex.Int64()), new(big.Int).SetUint64(header.Time))
	// 	return c, nil

	// case p.Abi.Events["TokenExchange"].ID:
	// 	event := new(curve.CurveV2PoolTokenExchange)
	// 	if err := state.Unpack(event, "TokenExchange", p.Abi, log); err != nil {
	// 		return nil, err
	// 	}
	// 	c := s.clone()
	// 	c.exchange(int(event.SoldId.Int64()), int(event.BoughtId.Int64()), event.TokensSold, event.TokensBought, new(big.Int).SetUint64(header.Time))
	// 	return c, nil

	case p.Abi.Events["AddLiquidity"].ID,
		p.Abi.Events["AddLiquidity0"].ID,
		p.Abi.Events["AddLiquidity1"].ID,
		p.Abi.Events["RemoveLiquidityOne"].ID,
		p.Abi.Events["RemoveLiquidityOne0"].ID,
		p.Abi.Events["TokenExchange"].ID,
		p.Abi.Events["TokenExchange0"].ID,
		p.Abi.Events["ClaimAdminFee"].ID:
		return nil, state.ErrInvalidLogReceived // cannot deduct state from these events

	default:
		p.Logger.Warn().Uint64("block", log.BlockNumber).Stringer("hash", log.TxHash).Stringer("log", log.Topics[0]).Msg("unrecognized log")
		return nil, nil
	}
}
