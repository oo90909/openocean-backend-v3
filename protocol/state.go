package protocol

import (
	"backend.v3/state"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type baseStatefulStateAware[S any] struct {
	state.StatefulLogSubscriber[S]
	initialized bool
}

func (aware *baseStatefulStateAware[S]) SetState(s *S, blockNumber uint64) {
	if !aware.initialized || aware.Invalid() {
		aware.Initialize(blockNumber, state.StatefulInitialization[S]{State: s, Nillable: true})
		aware.initialized = true
	} else {
		aware.StatefulLogSubscriber.SetState(s, blockNumber)
	}
}

func (aware *baseStatefulStateAware[S]) Stale() bool {
	return !aware.initialized || aware.Invalid()
}

type BaseStatefulProtocolFactory[FS any, S any] struct {
	baseStatefulStateAware[FS]
	BaseFactory[S]
	Abi *abi.ABI
}

type BaseStatefulProtocol[S any] struct {
	baseStatefulStateAware[S]
	BaseProtocol[S]
	Abi *abi.ABI
}
