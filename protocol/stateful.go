package protocol

import (
	"backend.v3/state"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type NilState struct{}

type baseStatefulStateAware[S any] struct {
	state.StatefulLogSubscriber[S]
	initialized bool
}

func (aware *baseStatefulStateAware[S]) SetStateAny(s any, blockNumber uint64) {
	cast := s.(*S) // this should be safe
	if !aware.initialized {
		aware.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast, Nillable: true})
		aware.initialized = true
	} else {
		aware.SetState(cast, blockNumber)
	}
}

func (aware *baseStatefulStateAware[S]) Stale() bool {
	return !aware.initialized || aware.Invalid()
}

type BaseStatefulProtocolFactory[S any] struct {
	baseStatefulStateAware[S]
	BaseFactory
	Abi *abi.ABI
}

func (f *BaseStatefulProtocolFactory[S]) AfterRegistered(_ FactoryRegistry) {
	f.Initialize(f.Context().LatestBlockNumber(), state.StatefulInitialization[S]{State: nil, Nillable: true})
}

type BaseStatefulProtocol[S any] struct {
	baseStatefulStateAware[S]
	BaseProtocol
	Abi *abi.ABI
}
