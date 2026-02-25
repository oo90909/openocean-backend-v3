package hooks

import (
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"backend.v3/abis/generated/uniswap"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var alphaAbi, _ = abi.JSON(strings.NewReader(`
[
     {
        "inputs":
        [
            {
                "internalType": "PoolId",
                "name": "poolId",
                "type": "bytes32"
            }
        ],
        "name": "isPoolStarted",
        "outputs":
        [
            {
                "internalType": "bool",
                "name": "",
                "type": "bool"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]
`))

type alphaBuilder struct {
	StatefulProtocolFactoryLike[protocol.NilState]

	hooksById sync.Map
}

func NewAlphaBuilder(ctx protocol.Context, alpha common.Address) UniswapV4HookBuilder {
	b := &alphaBuilder{}
	b.EnsureStatefulLogSubscriber(ctx, []common.Address{alpha}, nil)
	b.EnsureBaseFactory(ctx, alpha, name.ProtocolName("PancakeCLAlpha"))
	b.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(15 * time.Minute)
	b.BeforeInvalidate = func() bool {
		b.hooksById.Range(func(_, value any) bool {
			value.(*alphaHook).Invalidate()
			return true
		})
		return false
	}
	return b
}

func (b *alphaBuilder) Hooks() common.Address {
	return b.Address
}

func (b *alphaBuilder) Build(f protocol.Factory, poolId common.Hash, arg any) UniswapV4Hook {
	key := arg.(uniswap.ClPoolKey)
	if key.Hooks == b.Address {
		h := &alphaHook{
			poolId: poolId,
		}
		h.EnsureStatefulLogSubscriber(f.Context(), []common.Address{key.Hooks}, nil)
		h.EnsureBaseProtocolWithId(f, key.Hooks, fmt.Sprintf("%s-%s", key.Hooks, poolId))
		h.SkipSubscribe() // logs will be handled in factory
		return h
	}
	return nil
}

type alphaState struct {
	Started bool `json:"st"`
}

type alphaHook struct {
	StatefulProtocolLike[alphaState]

	poolId common.Hash
}

func (h *alphaHook) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &alphaState{Started: raws[0].(bool)}
}

func (h *alphaHook) Calls() []*multicall.ContractCall {
	return []*multicall.ContractCall{
		multicall.NewContract(h.Address(), &alphaAbi).Call("isPoolStarted", h.poolId),
	}
}

func (h *alphaHook) BeforeSwap(params uniswap.IPoolManagerSwapParams) (delta *big.Int, overrideFee *big.Int) {
	delta = new(big.Int)
	overrideFee = new(big.Int)

	state := h.StaleState()
	if state == nil {
		return
	}
	if !state.Started {
		delta.Set(InvalidDelta)
	}

	return
}

func (h *alphaHook) AfterSwap(params uniswap.IPoolManagerSwapParams, swapDelta, beforeSwapDelta *big.Int) *big.Int {
	// TODO only required for exact output
	return nil
}
