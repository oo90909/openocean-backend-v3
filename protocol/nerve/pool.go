package nerve

import (
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/nerve"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type nerveProtocol struct {
	protocol.BaseStatefulProtocol[nerveState]

	poolToken common.Address
	tokens    []token.Token
}

func (p *nerveProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &nerveState{
		Paused:      raws[0].(bool),
		TotalSupply: raws[2].(*big.Int),
	}
	swap := raws[1].([]any)
	if p.Abi == NerveAbi {
		s.InitialA = swap[0].(*big.Int)
		s.FutureA = swap[1].(*big.Int)
		s.InitialATime = swap[2].(*big.Int)
		s.FutureATime = swap[3].(*big.Int)
		s.SwapFee = swap[4].(*big.Int)
		s.AdminFee = swap[5].(*big.Int)
	}
	if p.Abi == SynapseAbi {
		s.InitialA = swap[0].(*big.Int)
		s.FutureA = swap[1].(*big.Int)
		s.InitialATime = swap[2].(*big.Int)
		s.FutureATime = swap[3].(*big.Int)
		s.SwapFee = swap[4].(*big.Int)
		s.AdminFee = swap[5].(*big.Int)
	}
	if p.Abi == OneBeamAbi {
		s.InitialA = swap[3].(*big.Int)
		s.FutureA = swap[4].(*big.Int)
		s.InitialATime = swap[5].(*big.Int)
		s.FutureATime = swap[6].(*big.Int)
		s.SwapFee = swap[1].(*big.Int)
		s.AdminFee = swap[2].(*big.Int)
	}
	s.Balances = make([]*big.Int, len(raws)-3)
	for i, v := range raws[3:] {
		s.Balances[i] = v.(*big.Int)
	}
	s.Constants = newConstants(p.tokens)
	return s
}

func (p *nerveProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("paused"),
		mc.Call("swapStorage"),
		multicall.NewContract(p.poolToken, abis.Erc20Abi).Call("totalSupply"),
	}
	for i := range p.tokens {
		calls = append(calls, mc.Call("getTokenBalance", uint8(i)))
	}
	return calls
}

func (p *nerveProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *nerveProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}

	fromIndex := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	toIndex := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.calculateSwap(fromIndex, toIndex, input), gas, nil
	}
}

func (p *nerveProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(to) })
	data, _ := p.Abi.Pack("swap", uint8(i), uint8(j), amount, constants.BigZero, constants.Deadline)

	value := constants.BigZero
	if from.Native() {
		value = amount
	}
	call := b.BuildCallWithTargetAndValue(data, p.Address(), value)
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

func (p *nerveProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		state.(*nerveState).Constants = newConstants(p.tokens)
	}
	return state, blockNumber, err
}

func (p *nerveProtocol) processLog(s *nerveState, log *types.Log, header *types.Header) (*nerveState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["NewAdminFee"].ID:
		event := new(nerve.NerveNewAdminFee)
		if err := state.Unpack(event, "NewAdminFee", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.AdminFee = event.NewAdminFee
		return c, nil
	case p.Abi.Events["NewSwapFee"].ID:
		event := new(nerve.NerveNewSwapFee)
		if err := state.Unpack(event, "NewSwapFee", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.SwapFee = event.NewSwapFee
		return c, nil
	case p.Abi.Events["RampA"].ID:
		event := new(nerve.NerveRampA)
		if err := state.Unpack(event, "RampA", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.InitialA = event.OldA
		c.FutureA = event.NewA
		c.InitialATime = event.InitialTime
		c.FutureATime = event.FutureTime
		return c, nil
	case p.Abi.Events["StopRampA"].ID:
		event := new(nerve.NerveStopRampA)
		if err := state.Unpack(event, "StopRampA", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.InitialA = event.CurrentA
		c.FutureA = event.CurrentA
		c.InitialATime = event.Time
		c.FutureATime = event.Time
		return c, nil
	case p.Abi.Events["AddLiquidity"].ID:
		event := new(nerve.NerveAddLiquidity)
		if err := state.Unpack(event, "AddLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.addLiquidity(event.TokenAmounts, event.Fees, event.LpTokenSupply)
		return c, nil

	case NerveAbi.Events["RemoveLiquidity"].ID:
		event := new(nerve.NerveRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", NerveAbi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.removeLiquidity(event.TokenAmounts, event.LpTokenSupply)
		return c, nil
	case OneBeamAbi.Events["RemoveLiquidity"].ID:
		event := new(nerve.OneBeamRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", OneBeamAbi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.removeLiquidity(event.TokenAmounts, event.TokenSupply)
		return c, nil

	case p.Abi.Events["RemoveLiquidityImbalance"].ID:
		event := new(nerve.NerveRemoveLiquidityImbalance)
		if err := state.Unpack(event, "RemoveLiquidityImbalance", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.removeLiquidityImbalance(event.TokenAmounts, event.Fees, event.LpTokenSupply)
		return c, nil

	case NerveAbi.Events["RemoveLiquidityOne"].ID:
		event := new(nerve.NerveRemoveLiquidityOne)
		if err := state.Unpack(event, "RemoveLiquidityOne", NerveAbi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.removeLiquidityOne(event.LpTokenAmount, int(event.BoughtId.Int64()), new(big.Int).SetUint64(header.Time))
		return c, nil
	case OneBeamAbi.Events["RemoveLiquidityOne"].ID:
		event := new(nerve.OneBeamRemoveLiquidityOne)
		if err := state.Unpack(event, "RemoveLiquidityOne", OneBeamAbi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.removeLiquidityOne(event.TokenAmount, int(event.TokenIndex.Int64()), new(big.Int).SetUint64(header.Time))
		return c, nil

	case p.Abi.Events["TokenSwap"].ID:
		event := new(nerve.NerveTokenSwap)
		if err := state.Unpack(event, "TokenSwap", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.swap(int(event.SoldId.Int64()), int(event.BoughtId.Int64()), event.TokensSold, event.TokensBought)
		return c, nil

	case SynapseAbi.Events["FlashLoan"].ID:
		// event := new(nerve.SynapseFlashLoan)
		// if err := state.Unpack(event, "FlashLoan", SynapseAbi, log); err != nil {
		// 	return nil, err
		// }
		// c := s.clone()
		// i := int(event.TokenIndex)
		// c.Balances[i] = new(big.Int).Add(c.Balances[i], new(big.Int).Sub(event.AmountFee, event.ProtocolFee))
		return nil, state.ErrInvalidLogReceived // TODO the balance may not be accurate

	// OneBeam events
	case OneBeamAbi.Events["NewFee"].ID:
		event := new(nerve.OneBeamNewFee)
		if err := state.Unpack(event, "NewFee", OneBeamAbi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.AdminFee = event.AdminFee
		c.SwapFee = event.Fee
		return c, nil
	case OneBeamAbi.Events["TokenExchange"].ID:
		event := new(nerve.OneBeamTokenExchange)
		if err := state.Unpack(event, "TokenExchange", OneBeamAbi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.swap(int(event.SoldId.Int64()), int(event.BoughtId.Int64()), event.TokensSold, event.TokensBought)
		return c, nil

	default:
		return nil, nil
	}
}
