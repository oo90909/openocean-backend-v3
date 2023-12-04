package trade

import (
	"go/token"
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/protocol/name"
	"backend.v3/route"
	"github.com/ethereum/go-ethereum/common"
)

type QuoteRequest struct {
	Id       string
	ChainId  chain.ChainId
	Caller   common.Address
	In       token.Token
	Out      token.Token
	Amount   *big.Int
	GasPrice *big.Int

	Disabled         set.Set[name.ProtocolName]
	DeepLevel        uint8
	Referrer         string
	ReferrerFee      uint64
	ReferrerFeeShare uint64
	Connectors       route.Connectors
	Flags            SwapFlags
}

type SwapRequest struct {
	QuoteRequest

	Account             common.Address
	Slippage            uint16
	PriorityReferrerFee uint64
	PriorityProtocols   set.Set[name.ProtocolName]
}

type SwapFlags uint64

const (
	DisableSlippageCollection SwapFlags = 1 << iota
	DisableGasOptimization
	DisableTradingFee
)

const (
	DisableUniswapV2Caller SwapFlags = 1 << 63
	DisableUniswapV3Caller SwapFlags = 1 << 62
)

func (sf SwapFlags) IsSet(f SwapFlags) bool {
	return sf&f > 0
}

func (sf SwapFlags) Set(f SwapFlags) SwapFlags {
	return sf | f
}
