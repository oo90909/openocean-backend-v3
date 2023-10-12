package protocol

import "backend.v3/state"

type BaseStatefulProtocolFactory[S any] struct {
	state.StatefulLogSubscriber[S]
	BaseProtocolFactory
}

func (f *BaseStatefulProtocolFactory[S]) SetState(state *S, blockNumber uint64) {

}
