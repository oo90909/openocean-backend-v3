package trade

import (
	"bytes"
	"fmt"
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/pkg/storage"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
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
	ReferrerFee      int
	ReferrerFeeShare int
	Connectors       []token.Token
	Flags            SwapFlags
	Fee              int
	DegenPool        set.Set[string]
	Adjustment       int
}

func (r *QuoteRequest) AmountAndFees() (amount, fee, feeShare *big.Int) {
	amount = new(big.Int).Set(r.Amount)
	if r.Referrer != constants.ZeroAddress && r.ReferrerFee > 0 {
		fee = new(big.Int).SetInt64(int64(min(r.ReferrerFee, 1000)))
		fee = fee.Mul(amount, fee).Div(fee, constants.FeeDenominator)
		amount = amount.Sub(amount, fee)
		feeShare = new(big.Int).SetInt64(int64(min(max(r.ReferrerFeeShare, 0), 10000)))
		feeShare = feeShare.Mul(fee, feeShare).Div(feeShare, constants.FeeDenominator)
		fee = fee.Sub(fee, feeShare)
	}
	return
}

func (r *QuoteRequest) EnsureGmxV2() {
	if r.ChainId == chain.Arbitrum {
		defer r.Disabled.Add(name.GmxV2Arb)
		if !r.Disabled.Has(name.GmxV2Arb) {
			r.Flags = r.Flags.Set(EnableGmxV2)
		}
	}
}

func (r *QuoteRequest) DisableGmxV2() {
	if r.ChainId == chain.Arbitrum {
		r.Flags = r.Flags.UnSet(EnableGmxV2)
		r.Disabled.Add(name.GmxV2Arb)
	}
}

type SwapRequest struct {
	QuoteRequest

	Caller              common.Address
	Account             common.Address
	Slippage            int
	PriorityReferrerFee int
	PriorityProtocols   set.Set[name.ProtocolName]
	Permit              Permit
	MinAmount           *big.Int
}

func (r *SwapRequest) AmountAndPriorityFees() (amount, fee, feeShare *big.Int) {
	amount = new(big.Int).Set(r.Amount)
	if r.Referrer != constants.ZeroAddress {
		fee = new(big.Int).SetInt64(int64(min(r.PriorityReferrerFee, r.ReferrerFee, 1000)))
		fee = fee.Mul(amount, fee).Div(fee, constants.FeeDenominator)
		amount = amount.Sub(amount, fee)
		feeShare = new(big.Int).SetInt64(int64(min(max(r.ReferrerFeeShare, 0), 10000)))
		feeShare = feeShare.Mul(fee, feeShare).Div(feeShare, constants.FeeDenominator)
		fee = fee.Sub(fee, feeShare)
	}
	return
}

func (r *SwapRequest) MinOutput(output *big.Int) *big.Int {
	output = new(big.Int).Set(output)
	return math.BigMax(output.Mul(output, big.NewInt(int64(10000-r.Slippage))).Div(output, constants.FeeDenominator), constants.BigOne)
}

const DegenPoolHeaderKey = "X-DEGEN-POOL"

type SwapFlags uint64

const (
	DisableSlippageCollection SwapFlags = 1 << iota // slippage collection is enabled by default
	DisableGasOptimization
	DisableTradingFee
	DisableSlippageThreshold
	EnableArbitrage
	StableDexesOnly
)

const (
	DisableUniswapV2Caller SwapFlags = 1 << 63
	DisableUniswapV3Caller SwapFlags = 1 << 62
	DisableDirectRoute     SwapFlags = 1 << 61
	DisableRfqProtocols    SwapFlags = 1 << 60
	EnableGmxV2            SwapFlags = 1 << 59
	DisableEffectiveInput  SwapFlags = 1 << 58
	EnableDegen            SwapFlags = 1 << 57
	ForceNextDirect        SwapFlags = 1 << 56 // Force next sub route thought it is directly routed, only internal use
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

func (sf SwapFlags) UnSet(flags ...SwapFlags) SwapFlags {
	for _, f := range flags {
		sf = sf & (^f)
	}
	return sf
}

func (sf SwapFlags) String() string {
	flags := make([]string, 0)
	if sf.IsSet(DisableSlippageCollection) {
		flags = append(flags, "SlippageCollectionDisabled")
	}
	if sf.IsSet(DisableGasOptimization) {
		flags = append(flags, "GasOptimizationDisabled")
	}
	if sf.IsSet(DisableDirectRoute) {
		flags = append(flags, "DirectRouteDisabled")
	}
	if sf.IsSet(EnableGmxV2) {
		flags = append(flags, "GmxV2Enabled")
	}
	return fmt.Sprintln(flags)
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
	Fee        float64 `json:"fee"`
	Native     bool    `json:"-"`
}

type Token struct {
	storage.Token
	Price float64 `json:"price"`
}

type Quote struct {
	In           Token       `json:"inToken"`
	Out          Token       `json:"outToken"`
	Input        string      `json:"inAmount"`
	Output       string      `json:"outAmount"`
	EstimatedGas string      `json:"estimatedGas"`
	DexOutputs   []DexOutput `json:"dexes,omitempty"`
	Path         *Path       `json:"path,omitempty"`
	Exchange     *string     `json:"exchange,omitempty"`
}

type QuoteDebug struct {
	Quote

	States map[string]string `json:"states"`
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
	RfqDeadline uint64        `json:"rfqDeadline"`
	GmxFee      uint64        `json:"gmxFee"`
	BlockNumber uint64        `json:"blockNumber"`

	MinOutputTooLarge bool `json:"-"`
}

type MultiSwapRequest struct {
	In []struct {
		Address  common.Address `json:"inTokenAddress"`
		Amount   string         `json:"amount"`
		Slippage int            `json:"slippage"`
	} `json:"inToken"`
	Out struct {
		Address common.Address `json:"outTokenAddress"`
	} `json:"outToken"`
	GasPrice       *big.Int       `json:"gasPrice"`
	Referrer       common.Address `json:"referrer"`
	DisabledDexIds string         `json:"disabledDexIds"`
	Account        common.Address `json:"account"`
}

type CompositeSwapRequest struct {
	ChainId    chain.ChainId
	In         []token.Token
	Out        token.Token
	Amount     []*big.Int
	GasPrice   *big.Int
	Disabled   set.Set[name.ProtocolName]
	DeepLevel  uint8
	Referrer   common.Address
	Connectors []token.Token
	Flags      SwapFlags
	Caller     common.Address
	Account    common.Address
	Slippage   []int
}

func (r *CompositeSwapRequest) Requests() []SwapRequest {
	requests := make([]SwapRequest, len(r.In))
	for i := range r.In {
		requests[i] = SwapRequest{
			QuoteRequest: QuoteRequest{
				ChainId:    r.ChainId,
				In:         r.In[i],
				Out:        r.Out,
				Amount:     r.Amount[i],
				GasPrice:   r.GasPrice,
				Disabled:   r.Disabled,
				DeepLevel:  r.DeepLevel,
				Referrer:   r.Referrer,
				Connectors: r.Connectors,
				Flags:      r.Flags,
			},
			Caller:   r.Caller,
			Account:  r.Account,
			Slippage: r.Slippage[i],
		}
		requests[i].DisableGmxV2()
	}
	return requests
}

type MultiSwap struct {
	In       []Token       `json:"inToken"`
	Out      Token         `json:"outToken"`
	From     string        `json:"from"`
	To       string        `json:"to"`
	Swap     []SingleSwap  `json:"swap"`
	GasPrice string        `json:"gasPrice"`
	ChainId  chain.ChainId `json:"chainId"`
}

type SingleSwap struct {
	Input     string `json:"inAmount"`
	Output    string `json:"outAmount"`
	MinOutput string `json:"minOutAmount"`
	Value     string `json:"value"`
	Data      string `json:"data"`
}

type Permit []byte

func (p Permit) Empty() bool {
	return len(p) == 0
}

func (p Permit) Valid() bool {
	return len(p) == 0 || len(p) == 4+32*11 || len(p) == 4+32*12 || len(p) == 4+32*7 || len(p) == 4+32*8
}

func (p Permit) Normalize(receiver common.Address) []byte {
	if p.Empty() {
		return p
	}
	if m := abis.Permit2Abi.Methods["permitTransferFrom"]; bytes.Equal(p[0:4], m.ID) {
		copy(p[4+32*4+12:], receiver[:])
	}
	return p[4:]
}

var (
	deprecatedOoe    = token.NewPartialToken(chain.Eth, common.HexToAddress("0x7778360F035C589fCE2f4eA5786CbD8B36e5396B"), 18)
	deprecatedOoeBsc = token.NewPartialToken(chain.Bsc, common.HexToAddress("0x9029FdFAe9A03135846381c7cE16595C3554e10A"), 18)

	coordinateTokens = []token.Token{
		token.NewPartialToken(chain.Eth, common.HexToAddress("0x173E552Bf97BBD50b455514ac52991Ef639ba703"), 9),  // SHIDO
		token.NewPartialToken(chain.Eth, common.HexToAddress("0xeD354cAE598148846aa9694254C854fc7051163c"), 18), // SHIDO
		token.NewPartialToken(chain.Bsc, common.HexToAddress("0x733Af324146DCfe743515D8D77DC25140a07F9e0"), 9),  // SHIDO
		token.NewPartialToken(chain.Bsc, common.HexToAddress("0x0B842c7b18bef85DAeA11F23E1daBe0d6671c19a"), 18), // SHIDO
	}
)

func DeprecatedToken(t token.Token) bool {
	return deprecatedOoe.Equals(t) || deprecatedOoeBsc.Equals(t)
}

func CoordinateToken(t token.Token) bool {
	return slices.IndexFunc(coordinateTokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

type ArbitrageRequest struct {
	Id       string
	ChainId  chain.ChainId
	Target   token.Token
	Pivot    token.Token
	Amount   *big.Int
	GasPrice *big.Int

	Disabled  set.Set[name.ProtocolName]
	DeepLevel uint8
	Caller    common.Address
	Account   common.Address
}

func (r *ArbitrageRequest) PivotFlags() (flags SwapFlags) {
	return flags.Set(
		DisableRfqProtocols,
		DisableSlippageCollection,
		DisableGasOptimization,
		DisableTradingFee,
	)
}

func (r *ArbitrageRequest) PivotSwap() (swap SwapRequest) {
	swap.ChainId = r.ChainId
	swap.In = r.Target
	swap.Out = r.Pivot
	swap.Amount = r.Amount
	swap.GasPrice = r.GasPrice
	swap.Disabled = r.Disabled

	swap.DeepLevel = r.DeepLevel
	swap.Flags = r.PivotFlags()
	swap.Caller = r.Caller
	swap.Account = swap.Caller
	swap.DisableGmxV2()

	return
}

func (r *ArbitrageRequest) TargetFlags() (flags SwapFlags) {
	return flags.Set(
		DisableRfqProtocols,
		DisableSlippageCollection,
		DisableGasOptimization,
		DisableTradingFee,
		DisableDirectRoute,
		DisableEffectiveInput,
	)
}

func (r *ArbitrageRequest) TargetSwap(amount *big.Int) (swap SwapRequest) {
	swap.ChainId = r.ChainId
	swap.In = r.Pivot
	swap.Out = r.Target
	swap.Amount = amount
	swap.GasPrice = r.GasPrice
	swap.Disabled = r.Disabled

	swap.DeepLevel = r.DeepLevel
	swap.Flags = r.TargetFlags()
	swap.Caller = r.Caller
	conf, _ := config.Chain(r.ChainId.Name())
	swap.Account = common.HexToAddress(conf.ArbitrageContract)
	swap.DisableGmxV2()

	return
}

type Arbitrage struct {
	Target       Token         `json:"target"`
	Pivot        Token         `json:"pivot"`
	Input        string        `json:"inAmount"`
	Output       string        `json:"outAmount"`
	EstimatedGas string        `json:"estimatedGas"`
	Routes       []Route       `json:"routes,omitempty"`
	From         string        `json:"from"`
	To           string        `json:"to"`
	Value        string        `json:"value"`
	GasPrice     string        `json:"gasPrice"`
	Data         string        `json:"data"`
	ChainId      chain.ChainId `json:"chainId"`
}
