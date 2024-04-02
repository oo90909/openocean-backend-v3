package virtuswap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/virtuswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
)

type virtuSwapProtocol struct {
	protocol.BaseStatefulProtocol[virtuSwapState]

	Token0 token.Token
	Token1 token.Token
	poolId common.Address
}

func (p *virtuSwapProtocol) Supports(t token.Token) bool {
	return p.Token0.Equals(t) || p.Token1.Equals(t)
}

func (p *virtuSwapProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &virtuSwapState{Paused: raws[0].(bool), Token0: virtuSwapToken(p.Token0), Token1: virtuSwapToken(p.Token1)}
	reserves := raws[1].([]interface{})
	state.Reserve0 = reserves[0].(*big.Int)
	state.Reserve1 = reserves[1].(*big.Int)
	state.Fee = big.NewInt(int64(raws[2].(uint16)))
	return state
}

func (p *virtuSwapProtocol) Calls() []*multicall.ContractCall {
	pairContract := multicall.NewContract(p.poolId, abis.Get(virtuswap.VirtuSwapPairABI))
	calls := []*multicall.ContractCall{pairContract.Call("closed")}
	calls = append(calls, pairContract.Call("getBalances"), pairContract.Call("fee"))
	return calls
}

func (p *virtuSwapProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	gas := big.NewInt(180_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *virtuSwapProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	router := p.Factory().(*VirtuSwapProtocolFactory).router
	data, _ := abis.Get(virtuswap.VirtuSwapRouterABI).Pack("swapExactTokensForTokens", []common.Address{from.Address(), to.Address()}, amount, constants.BigZero, receiver, math.MaxBig256)
	call := b.BuildCallWithTarget(data, router)
	bias := big.NewInt(4 + 32*1)
	approve, approveBias := b.SafeApproveCall(from, router, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *virtuSwapProtocol) processLog(s *virtuSwapState, log *types.Log, header *types.Header) (*virtuSwapState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["FeeChanged"].ID:
		event := new(virtuswap.VirtuSwapPairFeeChanged)
		if err := state.Unpack(event, "FeeChanged", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.Fee = big.NewInt(int64(event.Fee))
		return c, nil
	case p.Abi.Events["vSync"].ID:
		event := new(virtuswap.VirtuSwapPairVSync)
		if err := state.Unpack(event, "vSync", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.Reserve0 = event.Balance0
		c.Reserve1 = event.Balance1
		return c, nil
	default:
		return nil, nil
	}

}
