package uniswap

import (
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

func NewRestrictedUniswapV2LikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, router common.Address, fee *Fee, abi *abi.ABI) protocol.Factory {
	f := &UniswapV2LikeProtocolFactory{
		fee:           fee,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		builder: func(f *UniswapV2LikeProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol {
			p := &restrictedUniswapV2LikeProtocol{
				uniswapV2LikeProtocol: uniswapV2LikeProtocol{
					token0: token0,
					token1: token1,
					fee:    f.fee,
				},
				router: router,
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
			p.EnsureBaseProtocol(f, address)
			p.Flgs.Sendable = true
			p.Abi = UniswapV2PoolAbi
			return p
		},
		disabled: set.NewMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

type restrictedUniswapV2LikeProtocol struct {
	uniswapV2LikeProtocol
	router common.Address
}

func (p *restrictedUniswapV2LikeProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	// MeshSwap pools only support swap via routers, try to reduce gas cost
	var path *routerPath
	if v, ok := args.PrevValues()["uniswapPath"]; ok {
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
		if restricted, ok := args.Next[0].(*restrictedUniswapV2LikeProtocol); ok && restricted.router == p.router {
			args.Values()["uniswapPath"] = path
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

func (p *restrictedUniswapV2LikeProtocol) DisableUniswapV2Call() bool {
	return true
}
