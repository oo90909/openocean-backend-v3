package aegis

import (
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/hooks"
	"backend.v3/protocol/uniswap/math"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var aegisAbi, _ = abi.JSON(strings.NewReader(`
[
     {
        "inputs": [
            {
                "internalType": "PoolId",
                "name": "poolId",
                "type": "bytes32"
            }
        ],
        "name": "getManualFee",
        "outputs": [
            {
                "internalType": "uint24",
                "name": "manualFee",
                "type": "uint24"
            },
            {
                "internalType": "bool",
                "name": "isSet",
                "type": "bool"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
    {
        "inputs": [
            {
                "internalType": "PoolId",
                "name": "poolId",
                "type": "bytes32"
            }
        ],
        "name": "getFeeState",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "baseFee",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "surgeFee",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
    {
        "inputs": [
            {
                "internalType": "PoolId",
                "name": "poolId",
                "type": "bytes32"
            }
        ],
        "name": "getPoolPOLShare",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "poolSpecificPolShare",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]
`))

type AegisSpotBuilder struct {
	hooks.StatefulProtocolFactoryLike[protocol.NilState]

	policyManager     common.Address
	dynamicFeeManager common.Address
	hooksById         sync.Map
}

func NewAegisSpotBuilder(ctx protocol.Context, spot, policyManager, dynamicFeeManager common.Address) hooks.UniswapV4HookBuilder {
	b := &AegisSpotBuilder{
		policyManager:     policyManager,
		dynamicFeeManager: dynamicFeeManager,
	}
	b.EnsureStatefulLogSubscriber(ctx, []common.Address{spot}, nil)
	b.EnsureBaseFactory(ctx, spot, name.ProtocolName("AegisSpot"))
	b.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(15 * time.Minute)
	b.BeforeInvalidate = func() bool {
		b.hooksById.Range(func(_, value any) bool {
			value.(*aegisSpot).Invalidate()
			return true
		})
		return false
	}
	return b
}

func (b *AegisSpotBuilder) Hooks() common.Address {
	return b.Address
}

func (b *AegisSpotBuilder) Build(f protocol.Factory, poolId common.Hash, arg any) hooks.UniswapV4Hook {
	key := arg.(uniswap.PoolKey)
	if key.Hooks == b.Address {
		h := &aegisSpot{
			poolId:            poolId,
			policyManager:     b.policyManager,
			dynamicFeeManager: b.dynamicFeeManager,
		}
		h.EnsureStatefulLogSubscriber(f.Context(), []common.Address{key.Hooks}, nil)
		h.EnsureBaseProtocolWithId(f, key.Hooks, fmt.Sprintf("%s-%s", key.Hooks, poolId))
		h.SkipSubscribe() // logs will be handled in factory
		return h
	}
	return nil
}

type aegisState struct {
	ManualFee   *big.Int `json:"mf"`
	BaseFee     *big.Int `json:"bf"`
	SurgeFee    *big.Int `json:"sf"`
	ProtocolFee *big.Int `json:"pf"`
}

type aegisSpot struct {
	hooks.StatefulProtocolLike[aegisState]

	poolId            common.Hash
	policyManager     common.Address
	dynamicFeeManager common.Address
}

func (as *aegisSpot) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	var manualFee *big.Int
	if raws[0].([]any)[1].(bool) {
		manualFee = raws[0].([]any)[0].(*big.Int)
	}
	return &aegisState{
		ManualFee:   manualFee,
		BaseFee:     raws[1].([]any)[0].(*big.Int),
		SurgeFee:    raws[1].([]any)[1].(*big.Int),
		ProtocolFee: raws[2].(*big.Int),
	}
}

func (as *aegisSpot) Calls() []*multicall.ContractCall {
	policyManager := multicall.NewContract(as.policyManager, &aegisAbi)
	dynamicFeeManager := multicall.NewContract(as.dynamicFeeManager, &aegisAbi)
	return []*multicall.ContractCall{
		policyManager.Call("getManualFee", as.poolId),
		dynamicFeeManager.Call("getFeeState", as.poolId),
		policyManager.Call("getPoolPOLShare", as.poolId),
	}
}

func (as *aegisSpot) BeforeSwap(params uniswap.IPoolManagerSwapParams) (delta *big.Int, overrideFee *big.Int) {
	delta = new(big.Int)
	overrideFee = new(big.Int)

	state := as.StaleState()
	if state == nil {
		return
	}
	if state.ManualFee != nil {
		overrideFee.Set(state.ManualFee)
	} else {
		overrideFee.Add(state.BaseFee, state.SurgeFee)
	}
	if params.AmountSpecified.Sign() > 0 && state.ProtocolFee.Sign() > 0 {
		delta = math.MulDiv(params.AmountSpecified, overrideFee, constants.BigPows[6])
		delta = math.MulDiv(delta, state.ProtocolFee, constants.BigPows[6])
	}

	return
}

func (as *aegisSpot) AfterSwap(params uniswap.IPoolManagerSwapParams, swapDelta, beforeSwapDelta *big.Int) *big.Int {
	// TODO only required for exact output
	return nil
}
