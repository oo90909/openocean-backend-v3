package algebra

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/algebra"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/core/types"
)

type algebraProtocol struct {
	protocol.BaseStatefulProtocol[algebraState]

	token0 token.Token
	token1 token.Token
	config *Config
}

func (p *algebraProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	normalizer := p.config.StatePoolNormalizer
	if normalizer == nil {
		normalizer = AlgebraStatePoolNormalizer
	}
	return &algebraState{
		Pool:     normalizer(raws[0]).Ensure(p.bitmapQueryRange()),
		Balance0: raws[1].(*big.Int),
		Balance1: raws[2].(*big.Int),
	}
}

func (p *algebraProtocol) Calls() []*multicall.ContractCall {
	abi := p.config.StateMulticallAbi
	if abi == nil {
		abi = abis.Get(algebra.AlgebraStateMulticallABI)
	}
	mc := multicall.NewContract(p.config.StateMulticall, abi)
	return []*multicall.ContractCall{
		mc.Call(
			"getFullStateWithRelativeBitmaps",
			p.Factory().(*AlgebraProtocolFactory).Address,
			p.token0.Address(),
			p.token1.Address(),
			p.bitmapQueryRange(),
			p.bitmapQueryRange(),
		),
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *algebraProtocol) bitmapQueryRange() int16 {
	return 12 // should be adequate for large tickSpacing
}

func (p *algebraProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *algebraProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO gas price

	fee := state.Pool.Fees[0]
	if len(state.Pool.Fees) > 1 && to.SortsBefore(from) {
		fee = state.Pool.Fees[1]
	}

	pool := state.Pool.NewPool(p.token0, p.token1, fee)
	var targetBalance *big.Int
	if from.SortsBefore(to) {
		targetBalance = state.Balance1
	} else {
		targetBalance = state.Balance0
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, err := pool.GetOutputAmount(from, input, nil)
		if err != nil {
			return nil, nil, err
		}
		if output.Cmp(targetBalance) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *algebraProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, _ := b.SingleAndDirectRoute()
	amount := constants.BigOne
	exactOuput := args.NextRequireExactInput()
	if exactOuput {
		amount = new(big.Int).Neg(args.Output)
	} else if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}

	call, bias := b.UniswapV3Call(p.Address(), from, to, 0, amount, receiver, int(p.config.Variant))
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}

func (p *algebraProtocol) Identifier() string {
	return p.Factory().(*AlgebraProtocolFactory).identifier(p.token0, p.token1)
}

func (p *algebraProtocol) processLog(s *algebraState, log *types.Log, header *types.Header) (*algebraState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Mint"].ID:
		event := new(algebra.AlgebraPoolMint)
		if err := state.Unpack(event, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMint(event)
	case p.Abi.Events["Burn"].ID:
		event := new(algebra.AlgebraPoolBurn)
		if err := state.Unpack(event, "Burn", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurn(event)
	case p.Abi.Events["Flash"].ID:
		event := new(algebra.AlgebraPoolFlash)
		if err := state.Unpack(event, "Flash", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFlash(event)
	case p.Abi.Events["Collect"].ID:
		event := new(algebra.AlgebraPoolCollect)
		if err := state.Unpack(event, "Collect", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollect(event)
	case p.Abi.Events["TickSpacing"].ID:
		event := new(algebra.AlgebraPoolTickSpacing)
		if err := state.Unpack(event, "TickSpacing", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onTickSpacing(event)
	case p.Abi.Events["Fee"].ID:
		event := new(algebra.AlgebraPoolFee)
		if err := state.Unpack(event, "Fee", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFees([]uint64{uint64(event.Fee)})
	case p.Abi.Events["Fee0"].ID:
		event := new(algebra.AlgebraPoolFee0)
		if err := state.Unpack(event, "Fee0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFees([]uint64{uint64(event.FeeZto), uint64(event.FeeOtz)})
	case p.Abi.Events["Swap"].ID:
		event := new(algebra.AlgebraPoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event)
	default:
		return nil, nil
	}
}
