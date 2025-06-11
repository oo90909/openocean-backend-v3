package fluid

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/fluid"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type fluidDexProtocol struct {
	protocol.BaseStatefulProtocol[fluidDexState]

	token0 token.Token
	token1 token.Token
}

func (p *fluidDexProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *fluidDexProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	poolWithReserves := new(fluid.StructsPoolWithReserves)
	return &fluidDexState{
		DexReserves:              fromFluidDexReserves(abi.ConvertType(raws[0], poolWithReserves).(*fluid.StructsPoolWithReserves)),
		IsSwapAndArbitragePaused: raws[1].(*big.Int),
	}
}

func (p *fluidDexProtocol) Calls() []*multicall.ContractCall {
	resolverC := multicall.NewContract(p.Factory().(*FluidDexProtocolFactory).resolver, abis.Get(fluid.FluidResolverABI))
	pC := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		resolverC.Call("getPoolReservesAdjusted", p.Address()),
		pC.Call("readFromStorage", SLOT),
	}
}

func (p *fluidDexProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 160_000)
	swap0To1 := from.Equals(p.token0)
	syncTime := big.NewInt(time.Now().Unix())
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {

		if new(big.Int).Rsh(state.IsSwapAndArbitragePaused, 255).Cmp(constants.BigOne) == 0 {
			return constants.BigZero, gas, nil
		}

		amountInAdjusted := new(big.Int).Div(new(big.Int).Mul(input, constants.BigPows[12]), constants.BigPows[from.Decimals()])
		if amountInAdjusted.Cmp(constants.BigPows[6]) < 0 || amountInAdjusted.Cmp(X96) > 0 ||
			input.Cmp(TWO_DECIMALS) < 0 || input.Cmp(X128) > 0 {
			return constants.BigZero, gas, nil
		}
		return state.DexReserves.compute(swap0To1, amountInAdjusted, syncTime, to.Decimals()), gas, nil
	}
}

func (p *fluidDexProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	receiver := p.Receiver(b, args)
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	data, _ := p.Abi.Pack("swapIn", from.Equals(p.token0), amount, constants.BigZero, receiver)

	bias := big.NewInt(4 + 32)
	if from.Native() {
		call := b.BuildCallWithTargetAndValue(data, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		call := b.BuildCallWithTarget(data, p.Address())
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}

}
