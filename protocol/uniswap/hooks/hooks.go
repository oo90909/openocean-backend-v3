package hooks

import (
	"math/big"

	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

var InvalidDelta = constants.MaxU256.ToBig()

type UniswapV4Hook interface {
	Address() common.Address

	BeforeSwap(uniswap.IPoolManagerSwapParams) (*big.Int, *big.Int)

	AfterSwap(uniswap.IPoolManagerSwapParams, *big.Int, *big.Int) *big.Int
}

type UniswapV4HookBuilder interface {
	Hooks() common.Address
	// Build the hook for the given pool key, if the key is not supported, return nil
	Build(f protocol.Factory, poolId common.Hash, arg any) UniswapV4Hook
}

type StatefulProtocolFactoryLike[S any] struct {
	protocol.BaseStatefulProtocolFactory[S]
}

func (f *StatefulProtocolFactoryLike[S]) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	return nil
}

type StatefulProtocolLike[S any] struct {
	protocol.BaseStatefulProtocol[S]
}

func (p *StatefulProtocolLike[S]) Supports(t token.Token) bool {
	return false
}

func (p *StatefulProtocolLike[S]) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	return nil
}

func (p *StatefulProtocolLike[S]) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	panic("not implemented")
}

func NoopHooksBuilder(hooks common.Address) UniswapV4HookBuilder {
	return &noopHooksBuilder{hooks: hooks}
}

type noopHooksBuilder struct {
	hooks common.Address
}

func (b *noopHooksBuilder) Hooks() common.Address {
	return b.hooks
}

func (b *noopHooksBuilder) Build(f protocol.Factory, poolId common.Hash, arg any) UniswapV4Hook {
	return &noopHooks{hooks: b.hooks}
}

type noopHooks struct {
	hooks common.Address
}

func (h *noopHooks) Address() common.Address {
	return h.hooks
}

func (h *noopHooks) BeforeSwap(uniswap.IPoolManagerSwapParams) (*big.Int, *big.Int) {
	return constants.BigZero, constants.BigZero
}

func (h *noopHooks) AfterSwap(uniswap.IPoolManagerSwapParams, *big.Int, *big.Int) *big.Int {
	return constants.BigZero
}
