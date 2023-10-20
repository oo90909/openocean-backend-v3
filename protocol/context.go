package protocol

import (
	"fmt"
	"sync"

	"backend.v3/constants/chain"
	"backend.v3/state"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type Context interface {
	state.BlockManager
	FactoryRegistry
	Registry

	ChainId() chain.ChainId
}

type protocolContext struct {
	m         *state.DispatchBlockManager
	chainId   chain.ChainId
	factories map[string]Factory[any]
	protocols sync.Map
}

func (ctx *protocolContext) LatestBlockNumber() uint64 {
	return ctx.m.LatestBlockNumber()
}

func (ctx *protocolContext) ActiveBlockHeader() *types.Header {
	return ctx.m.ActiveBlockHeader()
}

func (ctx *protocolContext) SubscribeToLogs(subscriber state.LogSubscriber, addresses []common.Address, blockNumber uint64) error {
	return ctx.m.SubscribeToLogs(subscriber, addresses, blockNumber)
}

func (ctx *protocolContext) GetSubscriber(address common.Address) state.LogSubscriber {
	return ctx.m.GetSubscriber(address)
}

func (ctx *protocolContext) RegisterFactory(f Factory[any]) error {
	id := f.Id()
	if ctx.chainId != f.ChainId() {
		return fmt.Errorf("factory %s has different chainId", id)
	}
	if _, ok := ctx.factories[id]; ok {
		return fmt.Errorf("factory %s already registered", id)
	}
	ctx.factories[id] = f
	// TODO wrapping/rfq
	return nil
}

func (ctx *protocolContext) GetFactory(id string) (f Factory[any], ok bool) {
	f, ok = ctx.factories[id]
	return
}

func (ctx *protocolContext) RegisterProtocol(p Protocol[any]) error {
	if bp, ok := p.(ProtocolWithBackends[any]); ok {
		for _, b := range bp.Backends() {
			ctx.registerProtocol(b)
		}
	}
	if dp, ok := p.(ProtocolWithDelegates[any]); ok {
		for _, d := range dp.Delegates() {
			ctx.registerProtocol(d)
		}
	}
	ctx.registerProtocol(p)
	return nil
}

func (ctx *protocolContext) registerProtocol(p Protocol[any]) {
	id := p.Id()
	if exist, ok := ctx.protocols.Load(id); ok {
		if exist != p {
			ctx.DeleteProtocol(id)
			ctx.protocols.Store(id, p)
		}
	} else {
		ctx.protocols.Store(id, p)
	}
}

func (ctx *protocolContext) GetProtocol(id string) (Protocol[any], bool) {
	value, ok := ctx.protocols.Load(id)
	return value.(Protocol[any]), ok
}

func (ctx *protocolContext) DeleteProtocol(id string) bool {
	// TODO
	_, ok := ctx.protocols.LoadAndDelete(id)
	return ok
}
