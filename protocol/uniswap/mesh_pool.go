package uniswap

import (
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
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

type meshState struct {
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
	Reversed bool     `json:"rev"`
	Fee      *big.Int `json:"fee,omitempty"`
}

type meshProtocol struct {
	protocol.BaseStatefulProtocol[meshState]

	router common.Address
	token0 token.Token
	token1 token.Token
}

func (p *meshProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &meshState{
		Reserve0: raws[0].(*big.Int),
		Reserve1: raws[1].(*big.Int),
		Reversed: raws[2].(common.Address) == p.token1.Address(),
		Fee:      raws[3].(*big.Int),
	}
}

func (p *meshProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("reserve0"),
		mc.Call("reserve1"),
		mc.Call("token0"),
		mc.Call("fee"),
	}
}

func (p *meshProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *meshProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}

	inReserve, outReserve := state.Reserve0, state.Reserve1
	if from.Equals(p.token0) == state.Reversed {
		inReserve, outReserve = outReserve, inReserve
	}
	fn := state.Fee
	fd := big.NewInt(10000) // fixed
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(constants.MaxUint112) > 0 {
			return constants.BigZero, gas, nil
		}
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))              // input * (fd - fn)
		numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
		denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
		output := new(big.Int).Div(numerator, denominator)
		return output, gas, nil
	}
}

func (p *meshProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	// MeshSwap pools only support swap via routers, try to reduce gas cost
	var path *routerPath
	if v, ok := args.PrevValues()["meshPath"]; ok {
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
	if singleRoute, _ := b.SingleAndDirectRoute(); singleRoute && len(args.Next) == 1 {
		if mesh, ok := args.Next[0].(*meshProtocol); ok && mesh.router == p.router {
			args.Values()["meshPath"] = path
			return
		}
	}
	path.path = append(path.path, to.Address())

	receiver := p.Receiver(b, args)
	data, _ := routerAbi.Pack("swapExactTokensForTokens", path.amount, constants.BigZero, path.path, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.router)
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(path.from, p.router, path.amount)
	if path.firstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(path.from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, path.distribution)
	}
}

func (p *meshProtocol) Identifier() string {
	return p.Factory().(*MeshProtocolFactory).identifier(p.token0, p.token1)
}

func (p *meshProtocol) processLog(s *meshState, log *types.Log, header *types.Header) (*meshState, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.MeshPoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		return &meshState{
			Reserve0: sync.ReserveA,
			Reserve1: sync.ReserveB,
			Reversed: s.Reversed,
			Fee:      s.Fee,
		}, nil
	}
	return nil, nil
}
