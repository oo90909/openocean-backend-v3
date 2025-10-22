package uniswap

import (
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/virtuswap"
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

type virtuSwapState struct {
	Closed   bool     `json:"cls"`
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
	Fee      *big.Int `json:"f"`
}

type virtuSwapProtocol struct {
	protocol.BaseStatefulProtocol[virtuSwapState]

	router common.Address
	token0 token.Token
	token1 token.Token
}

func (p *virtuSwapProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *virtuSwapProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[1].([]any)
	return &virtuSwapState{
		Closed:   raws[0].(bool),
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Fee:      new(big.Int).SetUint64(uint64(raws[2].(uint16))),
	}
}

func (p *virtuSwapProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("closed"),
		mc.Call("getBalances"),
		mc.Call("fee"),
	}
}

func (p *virtuSwapProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Closed {
		return nil
	}
	inReserve, outReserve := state.Reserve0, state.Reserve1
	if to.SortsBefore(from) {
		inReserve, outReserve = outReserve, inReserve
	}
	fee := state.Fee
	fd := big.NewInt(1000) // fixed
	gas := gasstation.GetOrDefault(p, 180_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(constants.MaxUint112) > 0 {
			return constants.BigZero, gas, nil
		}
		inAmountWithFee := new(big.Int).Mul(input, fee)                                   // input * (fd - fn)
		numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
		denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
		output := new(big.Int).Div(numerator, denominator)
		return output, gas, nil
	}
}

func (p *virtuSwapProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *routerPath
	if v, ok := args.PrevValues()["virtuPath"]; ok {
		path = v.(*routerPath)
		path.path = append(path.path, from.Address())
	} else {
		path = &routerPath{
			from:         from,
			amount:       amount,
			distribution: b.Distribution(),
			path:         []common.Address{from.Address()},
			firstInRoute: b.FirstInRoute,
		}
	}
	if singleRoute, _ := b.SingleAndDirectRoute(); singleRoute && len(args.Siblings) == 0 && len(args.Next) == 1 {
		if virtu, ok := args.Next[0].(*virtuSwapProtocol); ok && virtu.router == p.router {
			args.Values()["virtuPath"] = path
			return
		}
	}
	path.path = append(path.path, to.Address())

	receiver := p.Receiver(b, args)
	data, _ := virtuRouteAbi.Pack("swapExactTokensForTokens", path.path, path.amount, constants.BigZero, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.router)
	bias := big.NewInt(4 + 32)
	approve, approveBias := b.SafeApproveCall(path.from, p.router, path.amount)
	if path.firstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(path.from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, path.distribution)
	}
}

func (p *virtuSwapProtocol) Identifier() string {
	return p.Factory().(*VirtuSwapProtocolFactory).identifier(p.token0, p.token1)
}

func (p *virtuSwapProtocol) processLog(s *virtuSwapState, log *types.Log, header *types.Header) (*virtuSwapState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["FeeChanged"].ID:
		event := new(virtuswap.VirtuSwapPairFeeChanged)
		if err := state.Unpack(event, "FeeChanged", p.Abi, log); err != nil {
			return nil, err
		}
		return &virtuSwapState{
			Closed:   s.Closed,
			Reserve0: s.Reserve0,
			Reserve1: s.Reserve1,
			Fee:      new(big.Int).SetUint64(uint64(event.Fee)),
		}, nil
	case p.Abi.Events["vSync"].ID:
		event := new(virtuswap.VirtuSwapPairVSync)
		if err := state.Unpack(event, "vSync", p.Abi, log); err != nil {
			return nil, err
		}
		return &virtuSwapState{
			Closed:   s.Closed,
			Reserve0: event.Balance0,
			Reserve1: event.Balance1,
			Fee:      s.Fee,
		}, nil
	default:
		return nil, nil
	}

}
