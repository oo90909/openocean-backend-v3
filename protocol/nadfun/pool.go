package nadfun

import (
	"math/big"
	"time"

	"backend.v3/abis"
	bondingcurve "backend.v3/abis/generated/bondindcurve"
	"backend.v3/abis/generated/nadfun"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/holiman/uint256"
)

var routerAbi = abis.Get(nadfun.NadFunRouterABI)

type nadFunState struct {
	IsLocked           bool     `json:"ilc"`
	IsGraduated        bool     `json:"igc"`
	RealNativeReserves *big.Int `json:"rnrc"`
	RealTokenReserves  *big.Int `json:"rtrc"`
	VirtualNative      *big.Int `json:"vnc"`
	VirtualToken       *big.Int `json:"vtc"`
	K                  *big.Int `json:"kc"`
	ProtocolFee        *big.Int `json:"pf"`
	TargetToken        *big.Int `json:"ttc"`
}

type nadFunProtocol struct {
	protocol.BaseStatefulProtocol[nadFunState]

	token token.Token
}

func (p *nadFunProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	curves := raws[2].([]any)
	feeConfig := raws[3].([]any)
	return &nadFunState{
		IsLocked:           raws[0].(bool),
		IsGraduated:        raws[1].(bool),
		RealNativeReserves: curves[0].(*big.Int),
		RealTokenReserves:  curves[1].(*big.Int),
		VirtualNative:      curves[2].(*big.Int),
		VirtualToken:       curves[3].(*big.Int),
		K:                  curves[4].(*big.Int),
		TargetToken:        curves[5].(*big.Int),
		ProtocolFee:        feeConfig[2].(*big.Int),
	}
}

func (p *nadFunProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Factory().(*NadFunProtocolFactory).curve, p.Abi)
	return []*multicall.ContractCall{
		mc.Call("isLocked", p.token.Address()),
		mc.Call("isGraduated", p.token.Address()),
		mc.Call("curves", p.token.Address()),
		mc.Call("feeConfig"),
	}
}

func (p *nadFunProtocol) Supports(t token.Token) bool {
	return p.token.Equals(t)
}

func (p *nadFunProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	isSell := to.Native()
	gas := gasstation.GetOrDefault(p, 280_000)

	s := state.toUint256()
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return s.compute(isSell, uint256.MustFromBig(input)), gas, nil
	}
}

func (p *nadFunProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	router := p.Factory().(*NadFunProtocolFactory).router
	if from.Native() {
		data, _ := routerAbi.Pack("buy", bondingcurve.IBondingCurveRouterBuyParams{
			AmountOutMin: constants.BigOne,
			Token:        to.Address(),
			To:           receiver,
			Deadline:     big.NewInt(int64(time.Now().Add(300 * time.Second).Unix())),
		})
		call := b.BuildCallWithTargetAndValue(data, router, amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		data, _ := routerAbi.Pack("sell", bondingcurve.IBondingCurveRouterSellParams{
			AmountIn:     amount,
			AmountOutMin: constants.BigOne,
			Token:        from.Address(),
			To:           receiver,
			Deadline:     big.NewInt(int64(time.Now().Add(30 * time.Second).Unix())),
		})
		call := b.BuildCallWithTarget(data, router)
		approve, approveBias := b.SafeApproveCall(from, router, amount)
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
