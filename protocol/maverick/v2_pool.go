package maverick

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/maverick"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
)

type maverickV2Protocol struct {
	protocol.BaseStatefulProtocol[maverickV2State]

	tokenA token.Token
	tokenB token.Token
}

func (p *maverickV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := abi.ConvertType(raws[0], new(maverick.IPoolState)).(*maverick.IPoolState)

	s := &maverickV2State{
		ActiveTick:       state.ActiveTick,
		Status:           state.Status,
		BinCounter:       state.BinCounter,
		ProtocolFeeRatio: state.ProtocolFeeRatio,
		TickSpacing:      raws[1].(*big.Int),
		Fee:              raws[2].(*big.Int),
		BalanceA:         raws[4].(*big.Int),
		BalanceB:         raws[5].(*big.Int),
	}

	var bins []maverick.IPoolInformationBinInfo
	abi.ConvertType(raws[3], &bins)
	s = s.setBins(bins)
	return s
}

func (p *maverickV2Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	information := multicall.NewContract(p.Factory().(*MaverickV2ProtocolFactory).information, abis.Get(maverick.MaverickPoolInformationABI))
	return []*multicall.ContractCall{
		mc.Call("getState"),
		mc.Call("tickSpacing"),
		mc.Call("fee"),
		information.Call("getActiveBins", p.Address(), constants.BigZero, constants.BigZero),
		multicall.NewContract(p.tokenA.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.tokenB.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *maverickV2Protocol) Supports(t token.Token) bool {
	return p.tokenA.Equals(t) || p.tokenB.Equals(t)
}

func (p *maverickV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *maverickV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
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

	call, bias := b.MaverickCall(p.Factory().(*MaverickV2ProtocolFactory).Address, p.Address(), from, to, amount, receiver)
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}

func (p *maverickV2Protocol) processLog(s *maverickV2State, log *types.Log, header *types.Header) (*maverickV2State, error) {
	switch log.Topics[0] {
	case p.Abi.Events["AddLiquidity"].ID:
		event := new(maverick.MaverickPoolAddLiquidity)
		if err := state.Unpack(event, "AddLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onAddLiquidity(event)
	case p.Abi.Events["RemoveLiquidity"].ID:
		event := new(maverick.MaverickPoolRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity(event)
	case p.Abi.Events["BinMerged"].ID:
		event := new(maverick.MaverickPoolBinMerged)
		if err := state.Unpack(event, "BinMerged", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBinMerged(event)
	case p.Abi.Events["BinMoved"].ID:
		event := new(maverick.MaverickPoolBinMoved)
		if err := state.Unpack(event, "BinMoved", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBinMoved(event)
	case p.Abi.Events["Swap"].ID:
		event := new(maverick.MaverickPoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event, p.tokenA, p.tokenB)
	default:
		return nil, nil
	}
}
