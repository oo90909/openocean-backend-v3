package registrar

import (
	"sync"
	"sync/atomic"

	"backend.v3/constants/chain"
	"backend.v3/protocol"
)

type register struct {
	f    func(protocol.Context)
	once sync.Once
	done atomic.Bool
}

var registers = map[chain.ChainId]*register{
	chain.Bsc: {f: registerBscFactories},
}

func RegisterFactories(chainId chain.ChainId) {
	ctx := protocol.ContextOfChain(chainId)
	if register, ok := registers[chainId]; ok {
		if !register.done.Load() {
			register.once.Do(func() {
				register.f(ctx)
				register.done.Store(true) // TODO
			})
		}
	} else {
		panic(chain.UnsupportedChainError(chainId))
	}
}
