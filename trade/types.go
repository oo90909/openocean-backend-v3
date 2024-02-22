package trade

import (
	"math/big"

	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/pkg/storage"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type QuoteRequest struct {
	Id       string
	ChainId  chain.ChainId
	In       token.Token
	Out      token.Token
	Amount   *big.Int
	GasPrice *big.Int

	Disabled         set.Set[name.ProtocolName]
	DeepLevel        uint8
	Referrer         common.Address
	ReferrerFee      uint64
	ReferrerFeeShare uint64
	Connectors       []token.Token
	Flags            SwapFlags
}

type SwapRequest struct {
	QuoteRequest

	Caller              common.Address
	Account             common.Address
	Slippage            int
	PriorityReferrerFee int64
	PriorityProtocols   set.Set[name.ProtocolName]
}

func (r *SwapRequest) amountWithoutFee() *big.Int {
	return new(big.Int).Set(r.Amount) // TODO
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
	DisableDirectRoute     SwapFlags = 1 << 61
)

func (sf SwapFlags) IsSet(f SwapFlags) bool {
	return sf&f > 0
}

func (sf SwapFlags) Set(flags ...SwapFlags) SwapFlags {
	for _, f := range flags {
		sf = sf | f
	}
	return sf
}

type DexOutput struct {
	Index  int    `json:"dexIndex"`
	Code   string `json:"dexCode"`
	Amount string `json:"swapAmount"`
}

type Path struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Parts  uint8   `json:"parts"`
	Routes []Route `json:"routes"`
}

type Route struct {
	Parts      uint8      `json:"parts"`
	Percentage float32    `json:"percentage"`
	SubRoutes  []SubRoute `json:"subRoutes"`
}

type SubRoute struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Parts uint8  `json:"parts"`
	Dexes []Dex  `json:"dexes"`
}

type Dex struct {
	Name       string  `json:"dex"`
	Id         string  `json:"id"`
	Parts      uint8   `json:"parts"`
	Percentage float32 `json:"percentage"`
	Native     bool    `json:"-"`
}

type Quote struct {
	In           storage.Token `json:"inToken"`
	Out          storage.Token `json:"outToken"`
	Input        string        `json:"inAmount"`
	Output       string        `json:"outAmount"`
	EstimatedGas string        `json:"estimatedGas"`
	DexOutputs   []DexOutput   `json:"dexes,omitempty"`
	Path         *Path         `json:"path,omitempty"`
}

type Swap struct {
	Quote

	MinOutput   string        `json:"minOutAmount"`
	From        string        `json:"from"`
	To          string        `json:"to"`
	Value       string        `json:"value"`
	GasPrice    string        `json:"gasPrice"`
	Data        string        `json:"data"`
	ChainId     chain.ChainId `json:"chainId"`
	RfqDeadline string        `json:"rfqDeadline"`
}
