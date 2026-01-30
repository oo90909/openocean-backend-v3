package something

import (
	"math/big"
	"time"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/something"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/holiman/uint256"
)

type curveProtocol struct {
	protocol.BaseStatefulProtocol[curveState]

	token token.Token
}

func (p *curveProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	var tokenInfo something.ISmthTokenFactoryTokenInfo
	abi.ConvertType(raws[0], &tokenInfo)
	return &curveState{
		AssetConfig: &AssetConfig{
			TradeFeeBpsNumerator: tokenInfo.AssetConfig.TradeFeeBpsNumerator,
		},
		IsCompleted:       tokenInfo.IsCompleted,
		LiquidityMigrated: tokenInfo.LiquidityMigrated,
		RTokenReserves:    tokenInfo.RTokenReserves,
		VQuoteReserves:    tokenInfo.VQuoteReserves,
		VTokenReserves:    tokenInfo.VTokenReserves,
		RQuoteReserves:    tokenInfo.RQuoteReserves,
	}
}

func (p *curveProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Factory().(*CurveProtocolFactory).factory, p.Abi)
	return []*multicall.ContractCall{
		mc.Call("tokenInfo", p.token.Address()),
	}
}

func (p *curveProtocol) Supports(t token.Token) bool {
	return p.token.Equals(t)
}

func (p *curveProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	isSell := to.Native()
	gas := gasstation.GetOrDefault(p, 300_000)
	s := state.toUint256()
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return s.compute(isSell, uint256.MustFromBig(input)), gas, nil
	}
}

func (p *curveProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	router := p.Factory().(*CurveProtocolFactory).factory
	if from.Native() {
		data, _ := p.Abi.Pack("buyWithNative",
			to.Address(), constants.BigOne, big.NewInt(int64(time.Now().Add(180*time.Second).Unix())),
		)
		call := b.BuildCallWithTargetAndValue(data, router, amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		data, _ := p.Abi.Pack("sellToken",
			from.Address(), amount, constants.BigOne, big.NewInt(int64(time.Now().Add(180*time.Second).Unix())),
		)
		call := b.BuildCallWithTarget(data, router)
		approve, approveBias := b.SafeApproveCall(from, router, amount)
		bias := big.NewInt(4 + 32)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
