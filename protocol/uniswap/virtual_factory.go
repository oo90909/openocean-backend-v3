package uniswap

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var virtualMixedAbi = abis.Get(uniswap.VirtualMixedABI)

type VirtualProtocolFactory struct {
	UniswapV2LikeProtocolFactory

	bonding common.Address // TODO tune calling router gas
	router  common.Address // TODO tune calling approve
	asset   token.Token
}

func NewVirtualProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, bonding, router common.Address, asset token.Token) protocol.Factory {
	f := &VirtualProtocolFactory{
		UniswapV2LikeProtocolFactory: UniswapV2LikeProtocolFactory{
			nils:          set.NewSyncMapSet[string](),
			nilsInStorage: set.NewSyncMapSet[string](),
			disabled:      set.NewMapSet[string](),
		},
		bonding: bonding,
		router:  router,
		asset:   asset,
	}
	f.builder = func(_ *UniswapV2LikeProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol {
		var base token.Token
		if token0.Equals(asset) {
			base = token1
		} else {
			base = token0
		}
		p := &virtualProtocol{base: base, asset: asset}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
		p.EnsureBaseProtocol(f, address)
		p.Abi = UniswapV2PoolAbi
		p.LogSubscriberConfig.Collaterals = []common.Address{bonding}
		return p
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(uniswap.UniswapV2FactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *VirtualProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if !from.Equals(f.asset) && !to.Equals(f.asset) {
		return nil
	}
	return f.UniswapV2LikeProtocolFactory.GetProtocols(from, to)
}
