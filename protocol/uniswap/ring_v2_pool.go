package uniswap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/ring"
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

type ringV2Protocol struct {
	uniswapV2LikeProtocol

	router common.Address
}

func (p *ringV2Protocol) Supports(t token.Token) bool {
	return p.token0.Wrapped().Equals(t) || p.token1.Wrapped().Equals(t)
}

func (p *ringV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	return &uniswapV2State{
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Balance0: raws[1].(*big.Int),
		Balance1: raws[2].(*big.Int),
	}
}

func (p *ringV2Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getReserves"),
		multicall.NewContract(p.token0.Wrapped().Address(), abis.Erc20Abi).Call("balanceOf", p.token0.Address()),
		multicall.NewContract(p.token1.Wrapped().Address(), abis.Erc20Abi).Call("balanceOf", p.token1.Address()),
	}
}

func (p *ringV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if from.Equals(p.token0.Wrapped()) {
		from, to = p.token0, p.token1
	} else {
		from, to = p.token1, p.token0
	}

	gas := gasstation.GetOrDefault(p, 200_000)
	c := p.uniswapV2LikeProtocol.Compute(from, to, blockNumber, args)
	if c == nil {
		return nil
	}
	return func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, _, err := c(i, input)
		return output, gas, err
	}
}

func (p *ringV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	realFrom, realTo := p.token0, p.token1
	if from.Equals(p.token1.Wrapped()) {
		realFrom, realTo = p.token1, p.token0
	}

	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *routerPath
	if v, ok := args.PrevValues()["ringPath"]; ok {
		path = v.(*routerPath)
		path.path = append(path.path, realFrom.Address())
	} else {
		path = &routerPath{
			from:         from,
			amount:       amount,
			distribution: b.Distribution(),
			path:         []common.Address{realFrom.Address()},
			firstInRoute: b.FirstInRoute,
		}
	}
	if len(args.Siblings) == 0 && len(args.Next) == 1 {
		if ring, ok := args.Next[0].(*ringV2Protocol); ok && ring.router == p.router {
			args.Values()["ringPath"] = path
			return
		}
	}
	path.path = append(path.path, realTo.Address())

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

func (p *ringV2Protocol) Identifier() string {
	return p.Factory().(*RingV2ProtocolFactory).identifier(p.token0.Wrapped(), p.token1.Wrapped())
}

func (p *ringV2Protocol) processLog(s *uniswapV2State, log *types.Log, header *types.Header) (*uniswapV2State, error) {
	if log.Address == p.token0.Address() || log.Address == p.token1.Address() {
		var delta *big.Int
		switch log.Topics[0] {
		case fewWrappedAbi.Events["Wrap"].ID:
			event := new(ring.FewWrapperWrap)
			if err := state.Unpack(event, "Wrap", fewWrappedAbi, log); err != nil {
				return nil, err
			}
			delta = new(big.Int).Set(event.Amount)
		case fewWrappedAbi.Events["Unwrap"].ID:
			event := new(ring.FewWrapperUnwrap)
			if err := state.Unpack(event, "Unwrap", fewWrappedAbi, log); err != nil {
				return nil, err
			}
			delta = new(big.Int).Neg(event.Amount)
		default:
			return nil, nil
		}

		if log.Address == p.token0.Address() {
			return &uniswapV2State{
				Reserve0: s.Reserve0,
				Reserve1: s.Reserve1,
				Balance0: delta.Add(s.Balance0, delta),
				Balance1: s.Balance1,
				Fee:      s.Fee,
			}, nil
		}
		return &uniswapV2State{
			Reserve0: s.Reserve0,
			Reserve1: s.Reserve1,
			Balance0: s.Balance0,
			Balance1: delta.Add(s.Balance1, delta),
			Fee:      s.Fee,
		}, nil
	}

	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.UniswapV2PoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		return &uniswapV2State{
			Reserve0: sync.Reserve0,
			Reserve1: sync.Reserve1,
			Balance0: s.Balance0,
			Balance1: s.Balance1,
			Fee:      s.Fee,
		}, nil
	}
	return nil, nil
}
