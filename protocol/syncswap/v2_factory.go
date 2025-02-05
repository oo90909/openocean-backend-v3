package syncswap

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/syncswap"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

func NewSyncSwapV2ClassicProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address) *SyncSwapProtocolFactory {
	f := &SyncSwapProtocolFactory{
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		builder: func(f *SyncSwapProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol {
			p := &syncSwapV2Protocol{
				syncSwapProtocol: syncSwapProtocol{token0: token0, token1: token1, stable: f.stable},
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
			p.EnsureBaseProtocol(f, address)
			p.Flgs.Sendable = true
			p.Flgs.Recievable = true
			p.Abi = abis.Get(syncswap.SyncSwapV2PoolABI)
			return p
		},
		disabled: set.NewMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(syncswap.SyncSwapFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func NewSyncSwapV2StableProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address) *SyncSwapProtocolFactory {
	f := &SyncSwapProtocolFactory{
		stable:        true,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		builder: func(f *SyncSwapProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol {
			p := &syncSwapV2Protocol{
				syncSwapProtocol: syncSwapProtocol{token0: token0, token1: token1, stable: f.stable},
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
			p.EnsureBaseProtocol(f, address)
			p.Flgs.Sendable = true
			p.Flgs.Recievable = true
			p.Abi = abis.Get(syncswap.SyncSwapV2PoolABI)
			return p
		},
		disabled: set.NewMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(syncswap.SyncSwapFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func NewSyncSwapAquaProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, fee common.Address) *SyncSwapProtocolFactory {
	f := &SyncSwapProtocolFactory{
		stable:        true,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		builder: func(f *SyncSwapProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol {
			p := &syncSwapAquaProtocol{token0: token0, token1: token1, fee: fee}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
			p.EnsureBaseProtocol(f, address)
			p.Flgs.Sendable = true
			p.Flgs.Recievable = true
			p.Abi = abis.Get(syncswap.SyncSwapAquaPoolABI)
			return p
		},
		disabled: set.NewMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(syncswap.SyncSwapFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}
