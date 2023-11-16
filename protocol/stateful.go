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

func (aware *baseStatefulStateAware[S]) InitializeState(s any, blockNumber uint64) {
	var cast *S
	if s != nil {
		cast = s.(*S)
	}
	if !aware.initialized {
		aware.Initialize(blockNumber, state.StatefulInitialization[S]{State: cast}) // TODO handle error
		aware.initialized = true
	}
}

func (aware *baseStatefulStateAware[S]) SetState(s any, blockNumber uint64) {
	var cast *S
	if s != nil {
		cast = s.(*S)
	}
	aware.StatefulLogSubscriber.SetState(cast, blockNumber)
}

func (aware *baseStatefulStateAware[S]) Stale() bool {
	return !aware.initialized || aware.Invalid()
}

type BaseStatefulProtocolFactory[S any] struct {
	baseStatefulStateAware[S]
	BaseFactory
	Abi *abi.ABI
}

type BaseStatefulProtocol[S any] struct {
	baseStatefulStateAware[S]
	BaseProtocol
	Abi *abi.ABI
}
