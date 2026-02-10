package tessera

import (
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
)

var (
	sampleSize = 15
)

type tesseraProtocol struct {
	protocol.BaseStatefulProtocol[tesseraState]

	tokens            []token.Token
	baseToQuoteInputs []*big.Int
	quoteToBaseInputs []*big.Int
}

func (p *tesseraProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	if len(raws) < 2 {
		return nil
	}

	baseInputs, quoteInputs := p.prefetchInputs()
	baseInputs = append([]*big.Int(nil), baseInputs...)
	quoteInputs = append([]*big.Int(nil), quoteInputs...)

	poolStateRaw := raws[0].([]any)

	isInitialised := raws[1].(bool)
	reserveOffset := 2
	reserves := make([]*big.Int, len(p.tokens))
	for i := range p.tokens {
		if reserveOffset+i < len(raws) {
			reserves[i] = raws[reserveOffset+i].(*big.Int)
			continue
		}
		reserves[i] = constants.BigZero
	}
	callIdx := reserveOffset + len(p.tokens)

	tradingEnabled, _ := poolStateRaw[5].(bool)
	poolOffset0 := toU256(poolStateRaw[0].(*big.Int))
	poolOffset1 := toU256(poolStateRaw[1].(*big.Int))

	var orderBook0 [20]poolStateLevel
	var orderBook1 [20]poolStateLevel
	if poolStateRaw[14] != nil {
		abi.ConvertType(poolStateRaw[14], &orderBook0)
	}
	if poolStateRaw[15] != nil {
		abi.ConvertType(poolStateRaw[15], &orderBook1)
	}
	// ============
	baseToQuoteAmounts := limitPrefetchPoints(applyShift(calculateCumulative(orderBookLevels(orderBook0[:]), poolOffset0)))
	quoteToBaseAmounts := limitPrefetchPoints(applyShift(calculateCumulative(orderBookLevels(orderBook1[:]), poolOffset1)))

	baseToQuotePrefetches := make([]PrefetchRate, 0, len(baseInputs))
	for i, amountIn := range baseInputs {
		if callIdx+i >= len(raws) {
			break
		}
		amountInRaw, amountOutRaw := parseSwapResult(raws[callIdx+i])
		if amountOutRaw == nil {
			break
		}
		var rate *abis.Uint256
		if amountInRaw != nil && amountInRaw.Sign() != 0 {
			rate = uint256.MustFromBig(amountOutRaw)
		}
		baseToQuotePrefetches = append(baseToQuotePrefetches, PrefetchRate{
			AmountIn: uint256.MustFromBig(amountIn),
			Rate:     rate,
		})
	}
	callIdx += len(baseInputs)

	quoteToBasePrefetches := make([]PrefetchRate, 0, len(quoteInputs))
	for i, amountIn := range quoteInputs {
		if callIdx+i >= len(raws) {
			break
		}
		amountInRaw, amountOutRaw := parseSwapResult(raws[callIdx+i])
		if amountOutRaw == nil {
			break
		}
		var rate *abis.Uint256
		if amountInRaw != nil && amountInRaw.Sign() != 0 {
			rate = uint256.MustFromBig(amountOutRaw)
		}
		quoteToBasePrefetches = append(quoteToBasePrefetches, PrefetchRate{
			AmountIn: uint256.MustFromBig(amountIn),
			Rate:     rate,
		})
	}

	var maxB2Q, maxQ2B *abis.Uint256
	if len(baseToQuotePrefetches) > 0 {
		maxB2Q = baseToQuotePrefetches[len(baseToQuotePrefetches)-1].AmountIn.Clone()
	}
	if len(quoteToBasePrefetches) > 0 {
		maxQ2B = quoteToBasePrefetches[len(quoteToBasePrefetches)-1].AmountIn.Clone()
	}
	maxB2Q = applyFillFactor(maxB2Q)
	maxQ2B = applyFillFactor(maxQ2B)

	if len(baseToQuoteAmounts) > 0 {
		p.baseToQuoteInputs = u256ToBigSlice(baseToQuoteAmounts)
	}
	if len(quoteToBaseAmounts) > 0 {
		p.quoteToBaseInputs = u256ToBigSlice(quoteToBaseAmounts)
	}

	return &tesseraState{
		Reserves:              reserves,
		MaxBaseToQuoteAmount:  maxB2Q,
		BaseToQuotePrefetches: baseToQuotePrefetches,
		MaxQuoteToBaseAmount:  maxQ2B,
		QuoteToBasePrefetches: quoteToBasePrefetches,
		TradingEnabled:        tradingEnabled,
		IsInitialised:         isInitialised,
	}
}

func (p *tesseraProtocol) Calls() []*multicall.ContractCall {
	factory := p.Factory().(*TesseraProtocolFactory)
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("poolState"),
		mc.Call("isInitialised"),
	}
	for i := range p.tokens {
		calls = append(calls,
			multicall.NewContract(p.tokens[i].Address(), abis.Erc20Abi).Call("balanceOf", factory.treasury),
		)
	}

	baseInputs, quoteInputs := p.prefetchInputs()
	swap := multicall.NewContract(factory.swap, p.Abi)
	for _, amount := range baseInputs {
		calls = append(calls, swap.Call("tesseraSwapViewAmounts", p.tokens[0].Address(), p.tokens[1].Address(), amount))
	}
	for _, amount := range quoteInputs {
		calls = append(calls, swap.Call("tesseraSwapViewAmounts", p.tokens[1].Address(), p.tokens[0].Address(), amount))
	}
	return calls
}

func (p *tesseraProtocol) tokenIndex(a common.Address) int {
	return slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == a })
}

func (p *tesseraProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *tesseraProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 400_000)
	indexIn := p.tokenIndex(from.Address())
	indexOut := p.tokenIndex(to.Address())
	if indexIn < 0 || indexOut < 0 {
		return nil
	}
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := state.compute(indexIn == 0, input)
		if len(state.Reserves) > indexOut && state.Reserves[indexOut] != nil {
			if output.Cmp(state.Reserves[indexOut]) > 0 {
				output = constants.BigZero
			}
		}
		return output, gas, nil
	}
}

func (p *tesseraProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	swap := p.Factory().(*TesseraProtocolFactory).swap
	data, _ := p.Abi.Pack("tesseraSwapWithAllowances", from.Address(), to.Address(), amount, constants.BigZero, receiver, []byte{})
	call := b.BuildCallWithTarget(data, swap)
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, swap, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *tesseraProtocol) prefetchInputs() ([]*big.Int, []*big.Int) {
	if len(p.baseToQuoteInputs) == 0 && len(p.tokens) > 0 {
		p.baseToQuoteInputs = defaultSampleInputs(p.tokens[0])
	}
	if len(p.quoteToBaseInputs) == 0 && len(p.tokens) > 1 {
		p.quoteToBaseInputs = defaultSampleInputs(p.tokens[1])
	}
	return p.baseToQuoteInputs, p.quoteToBaseInputs
}

func defaultSampleInputs(t token.Token) []*big.Int {
	samples := make([]*big.Int, sampleSize)
	var start int
	if t.Decimals() < uint8(sampleSize/2) {
		start = 0
	} else {
		start = int(t.Decimals()) - sampleSize/2
	}
	for i := range sampleSize {
		samples[i] = new(big.Int).Set(constants.BigPows[uint8(start+i)])
	}
	return samples
}

func orderBookLevels(levels []poolStateLevel) []liquidityLevel {
	orderbook := make([]liquidityLevel, 0, len(levels))
	for _, level := range levels {
		if level.Active != nil && level.Active.Sign() != 0 {
			break
		}
		if level.Amount == nil || level.Amount.Sign() == 0 {
			continue
		}
		price := uint64(0)
		if level.Price != nil {
			price = level.Price.Uint64()
		}
		orderbook = append(orderbook, liquidityLevel{
			Amount: uint256.MustFromBig(level.Amount),
			Price:  price,
		})
	}
	return orderbook
}

func calculateCumulative(levels []liquidityLevel, offset *abis.Uint256) []*abis.Uint256 {
	if offset == nil || len(levels) == 0 {
		return nil
	}
	cumulative := make([]*abis.Uint256, 0, len(levels))
	sum := uint256.NewInt(0)

	activeIdx := -1
	skippedSum := uint256.NewInt(0)
	for i, level := range levels {
		if offset.Cmp(new(abis.Uint256).Add(skippedSum, level.Amount)) >= 0 {
			skippedSum.Add(skippedSum, level.Amount)
			continue
		}
		activeIdx = i
		break
	}
	if activeIdx == -1 {
		return nil
	}
	currentOffset := new(abis.Uint256).Sub(offset, skippedSum)
	for i := activeIdx; i < len(levels); i++ {
		levelRemaining := new(abis.Uint256)
		if i == activeIdx {
			if levels[i].Amount.Cmp(currentOffset) > 0 {
				levelRemaining.Sub(levels[i].Amount, currentOffset)
			} else {
				continue
			}
		} else {
			levelRemaining.Set(levels[i].Amount)
		}
		sum.Add(sum, levelRemaining)
		cumulative = append(cumulative, new(abis.Uint256).Set(sum))
	}
	return cumulative
}

func applyShift(points []*abis.Uint256) []*abis.Uint256 {
	for _, point := range points {
		shift := new(abis.Uint256).Div(point, uint256.NewInt(1000))
		if shift.IsZero() && point.CmpUint64(100) > 0 {
			shift.SetUint64(100)
		}
		if !shift.IsZero() {
			point.Sub(point, shift)
		}
	}
	return points
}

func limitPrefetchPoints(points []*abis.Uint256) []*abis.Uint256 {
	if len(points) > 20 {
		return points[:20]
	}
	return points
}

func parseSwapResult(raw any) (*big.Int, *big.Int) {
	result, ok := raw.([]any)
	if !ok || len(result) < 2 {
		return nil, nil
	}
	amountIn, _ := result[0].(*big.Int)
	amountOut, _ := result[1].(*big.Int)
	return amountIn, amountOut
}

func toU256(value *big.Int) *abis.Uint256 {
	if value == nil {
		return nil
	}
	out, _ := uint256.FromBig(value)
	return out
}

func u256ToBigSlice(values []*abis.Uint256) []*big.Int {
	if len(values) == 0 {
		return nil
	}
	out := make([]*big.Int, len(values))
	for i, value := range values {
		out[i] = value.ToBig()
	}
	return out
}
