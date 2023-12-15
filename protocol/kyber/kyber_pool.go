package kyber

import (
	"math/big"

	"backend.v3/abis/generated/kyber"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/core/types"
)

const bps uint32 = 10000

type kyberSwapState struct {
	Reserve0  *big.Int `json:"rsv0"`
	Reserve1  *big.Int `json:"rsv1"`
	VReserve0 *big.Int `json:"vrsv0"`
	VReserve1 *big.Int `json:"vrsv1"`
	Fee       *big.Int `json:"fee"`
	AmpBps    uint32   `json:"amp"`
}

type kyberSwapProtocol struct {
	protocol.BaseStatefulProtocol[kyberSwapState]

	token0 token.Token
	token1 token.Token
}

/// implements state.MulticallStateAware

func (p *kyberSwapProtocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	reserves := rawArray[0].([]any)
	state := &kyberSwapState{
		Reserve0:  reserves[0].(*big.Int),
		Reserve1:  reserves[1].(*big.Int),
		VReserve0: reserves[2].(*big.Int),
		VReserve1: reserves[3].(*big.Int),
		Fee:       reserves[4].(*big.Int),
		AmpBps:    rawArray[1].(uint32),
	}
	return state
}

func (p *kyberSwapProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{mc.Call("getTradeInfo"), mc.Call("ampBps")}
	return calls
}

func (p *kyberSwapProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *kyberSwapProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}

	inVReserve, outVReserve, outReserve := state.VReserve0, state.VReserve1, state.Reserve0
	if from.Equals(p.token1) {
		inVReserve, outVReserve, outReserve = outVReserve, inVReserve, state.Reserve1
	}
	fn := state.Fee
	fd := constants.BigPows[18]
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))
		inAmountWithFee = inAmountWithFee.Div(inAmountWithFee, fd)
		numerator := new(big.Int).Mul(inAmountWithFee, outVReserve)
		denominator := new(big.Int).Add(inAmountWithFee, inVReserve)
		output := new(big.Int)
		if denominator.Cmp(output) > 0 {
			output = output.Div(numerator, denominator)
		}
		if output.Cmp(outReserve) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *kyberSwapProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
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

	call := b.KyberSwapCall(p.Address(), from, to, receiver)
	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *kyberSwapProtocol) Identifier() string {
	return p.Factory().(*KyberSwapProtocolFactory).identifier(p.token0, p.token1)
}

func (p *kyberSwapProtocol) processLog(s *kyberSwapState, log *types.Log, header *types.Header) (*kyberSwapState, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(kyber.KyberSwapPoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		result := &kyberSwapState{
			Reserve0: sync.Reserve0,
			Reserve1: sync.Reserve1,
			Fee:      s.Fee,
		}
		if s.AmpBps != bps {
			result.VReserve0, result.VReserve1 = sync.VReserve0, sync.VReserve1
		} else {
			result.VReserve0, result.VReserve1 = sync.Reserve0, sync.Reserve1
		}
		return result, nil
	}

	if log.Topics[0] == p.Abi.Events["Swap"].ID {
		swap := new(kyber.KyberSwapPoolSwap)
		if err := state.Unpack(swap, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return &kyberSwapState{
			Reserve0:  s.Reserve0,
			Reserve1:  s.Reserve1,
			VReserve0: s.VReserve0,
			VReserve1: s.VReserve1,
			Fee:       swap.FeeInPrecision,
		}, nil
	}

	return nil, nil
}
