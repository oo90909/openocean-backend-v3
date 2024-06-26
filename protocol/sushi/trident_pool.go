package sushi

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/sushi"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type tridentProtocol struct {
	protocol.BaseStatefulProtocol[tridentState]

	token0 token.Token
	token1 token.Token
	stable bool
	bento  common.Address
}

func (p *tridentProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	totals0 := raws[2].([]any)
	totals1 := raws[3].([]any)
	return &tridentState{
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Fee:      raws[1].(*big.Int),
		Totals0: &totals{
			Elastic: totals0[0].(*big.Int),
			Base:    totals0[1].(*big.Int),
		},
		Totals1: &totals{
			Elastic: totals1[0].(*big.Int),
			Base:    totals1[1].(*big.Int),
		},
	}
}

func (p *tridentProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	bento := multicall.NewContract(p.bento, bentoAbi)
	calls := make([]*multicall.ContractCall, 0, 4)

	if p.stable {
		calls = append(calls, mc.Call("getReserves0"))
	} else {
		calls = append(calls, mc.Call("getReserves"))
	}
	return append(calls,
		mc.Call("swapFee"),
		bento.Call("totals", p.token0.Address()),
		bento.Call("totals", p.token1.Address()),
	)
}

func (p *tridentProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *tridentProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input, p.stable), gas, nil
	}
}

func (p *tridentProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	unwrapBento := true
	allTrident := args.EverySiblings(func(p protocol.Protocol) bool {
		_, ok := p.(*tridentProtocol)
		return ok
	})
	// if all protocols in the current sub route are trident, no need to unwrap from bento
	if allTrident && len(args.Next) == 1 {
		if _, ok := args.Next[0].(*tridentProtocol); ok {
			receiver = args.Next[0].Address()
			unwrapBento = false
		}
	}

	input := from.Address()
	if from.Native() {
		input = from.Wrapped().Address()
	}
	arguments := abi.Arguments{
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.BoolType},
	}
	calldata, _ := arguments.Pack(input, receiver, unwrapBento)
	data, _ := p.Abi.Pack("swap", calldata)
	call := b.BuildCallWithTarget(data, p.Address())

	singleRoute, _ := b.SingleAndDirectRoute()
	if singleRoute && len(args.Prev) > 0 && slices.Every(args.Prev, func(_ int, p protocol.Protocol) bool {
		_, ok := p.(*tridentProtocol)
		return ok
	}) {
		// balance already synchronized
		b.Append(call)
	} else {
		amount := constants.BigOne
		if b.FirstInRoute {
			amount = b.EffectiveInput()
		}
		if from.Native() {
			input = constants.ZeroAddress
		}
		data, _ = bentoAbi.Pack("deposit", input, b.Request.Caller, p.Address(), amount, constants.BigZero)
		var deposit openocean.IOpenOceanCallerCallDescription
		if from.Native() {
			deposit = b.BuildCallWithTargetAndValue(data, p.bento, amount)
		} else {
			deposit = b.BuildCallWithTarget(data, p.bento)
		}
		bias := big.NewInt(4 + 32*3)

		if from.Native() {
			if b.FirstInRoute {
				b.Append(deposit, call)
			} else {
				b.SingleDistributionCall(from, deposit, bias).Append(call)
			}
		} else {
			approve, approveBias := b.SafeApproveCall(from, p.bento, amount)
			if b.FirstInRoute {
				b.Append(approve, deposit, call)
			} else {
				b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, deposit}, []*big.Int{approveBias, bias}).Append(call)
			}
		}
	}
}

func (p *tridentProtocol) processLog(s *tridentState, log *types.Log, header *types.Header) (*tridentState, error) {
	if log.Address == p.bento {
		switch log.Topics[0] {
		case bentoAbi.Events["LogDeposit"].ID:
			event := new(sushi.BentoBoxLogDeposit)
			if err := state.Unpack(event, "LogDeposit", bentoAbi, log); err != nil {
				return nil, err
			}
			if p.token0.Address() == event.Token || p.token1.Address() == event.Token {
				return s.delta(event.Amount, event.Share, p.token0.Address() == event.Token), nil
			}
			return nil, nil
		case bentoAbi.Events["LogWithdraw"].ID:
			event := new(sushi.BentoBoxLogWithdraw)
			if err := state.Unpack(event, "LogWithdraw", bentoAbi, log); err != nil {
				return nil, err
			}
			if p.token0.Address() == event.Token || p.token1.Address() == event.Token {
				return s.delta(new(big.Int).Neg(event.Amount), new(big.Int).Neg(event.Share), p.token0.Address() == event.Token), nil
			}
			return nil, nil
		case bentoAbi.Events["LogStrategyProfit"].ID:
			event := new(sushi.BentoBoxLogStrategyProfit)
			if err := state.Unpack(event, "LogStrategyProfit", bentoAbi, log); err != nil {
				return nil, err
			}
			if p.token0.Address() == event.Token || p.token1.Address() == event.Token {
				return s.delta(event.Amount, constants.BigZero, p.token0.Address() == event.Token), nil
			}
			return nil, nil
		case bentoAbi.Events["LogStrategyLoss"].ID:
			event := new(sushi.BentoBoxLogStrategyLoss)
			if err := state.Unpack(event, "LogStrategyLoss", bentoAbi, log); err != nil {
				return nil, err
			}
			if p.token0.Address() == event.Token || p.token1.Address() == event.Token {
				return s.delta(new(big.Int).Neg(event.Amount), constants.BigZero, p.token0.Address() == event.Token), nil
			}
			return nil, nil
		case bentoAbi.Events["LogFlashLoan"].ID:
			event := new(sushi.BentoBoxLogFlashLoan)
			if err := state.Unpack(event, "LogFlashLoan", bentoAbi, log); err != nil {
				return nil, err
			}
			if p.token0.Address() == event.Token || p.token1.Address() == event.Token {
				return s.delta(event.FeeAmount, constants.BigZero, p.token0.Address() == event.Token), nil
			}
			return nil, nil
		default:
			return nil, nil
		}
	}

	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		event := new(sushi.TridentPoolSync)
		if err := state.Unpack(event, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		return &tridentState{
			Reserve0: event.Reserve0,
			Reserve1: event.Reserve1,
			Fee:      s.Fee,
			Totals0:  s.Totals0,
			Totals1:  s.Totals1,
		}, nil
	}

	return nil, nil
}
