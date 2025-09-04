package ekubo

import (
	"math/big"

	"backend.v3/abis/generated/ekubo"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	ekubomath "backend.v3/protocol/ekubo/math"

	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
)

type ekuboProtocol struct {
	protocol.BaseStatefulProtocol[ekuboState]

	token0        token.Token
	token1        token.Token
	poolKey       ekubo.PoolKey
	fee           uint64
	tickSpacing   uint32
	extensionType ExtensionType
}

func (p *ekuboProtocol) NormalizeState(raw any, blockNumber uint64) any {
	state := &ekuboState{ExtensionType: p.extensionType}
	switch p.extensionType {
	case ExtensionTypeTwamm:
		state.Twamm = normalizeTwammState(raw)
	case ExtensionTypeBase, ExtensionTypeMevResist:
		state.Base = normalizeBaseState(raw)
	case ExtensionTypeFullRange, ExtensionTypeOracle:
		state.FullRange = normalizeFullRangeState(raw)
	}
	return state
}

func (p *ekuboProtocol) Calls() []*multicall.ContractCall {
	switch p.extensionType {
	case ExtensionTypeTwamm:
		mc := multicall.NewContract(p.Factory().(*EkuboProtocolFactory).twammDataFetcher, twammDataFetcherAbi)
		return []*multicall.ContractCall{
			mc.Call("getPoolState", p.poolKey),
		}
	default:
		mc := multicall.NewContract(p.Factory().(*EkuboProtocolFactory).dataFetcher, dataFetcherAbi)
		return []*multicall.ContractCall{
			mc.Call("getQuoteData", []ekubo.PoolKey{p.poolKey}, minTickSpacingsPerPool),
		}
	}
}

func (p *ekuboProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *ekuboProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 180_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, from.Equals(p.token1), p.fee, p.tickSpacing), gas, nil
	}
}

func (p *ekuboProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	sqrtRatioLimit := ekubomath.MaxSqrtRatioRaw
	if from.Equals(p.token0) {
		sqrtRatioLimit = ekubomath.MinSqrtRatioRaw
	}

	data, _ := p.Abi.Pack("swap", p.poolKey, from.Equals(p.token1), amount, sqrtRatioLimit, constants.BigZero, constants.BigZero, receiver)
	bias := big.NewInt(4 + 4*32)

	if from.Native() {
		call := b.BuildCallWithTargetAndValue(data, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		call := b.BuildCallWithTarget(data, p.Address())
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCallWith(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, b.Distribution())
		}
	}
}
