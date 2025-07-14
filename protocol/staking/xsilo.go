package staking

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

var _PRECISION = constants.BigPows[18]
var MAX_REDEEM_RATIO = _PRECISION // 1:1

type XSiloProtocolFactory struct {
	protocol.BaseFactory

	silo  token.Token
	xsilo token.Token
	p     protocol.Protocol
}

func NewXSiloProtocolFactory(ctx protocol.Context, name name.ProtocolName, silo, xsilo token.Token) protocol.Factory {
	f := &XSiloProtocolFactory{silo: silo, xsilo: xsilo}
	f.EnsureBaseFactory(ctx, xsilo.Address(), name)
	f.Flgs.Wrapping = true

	p := &xsiloProtocol{silo: silo, xsilo: xsilo}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{xsilo.Address()}, nil)
	p.EnsureBaseProtocol(f, xsilo.Address())
	p.Abi = abis.Get(staking.XSiloABI)
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	p.Flgs.Sendable = true
	f.p = p

	return f
}

func (f *XSiloProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.silo.Equals(from) && f.xsilo.Equals(to)) || (f.xsilo.Equals(from) && f.silo.Equals(to)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

func (f *XSiloProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.xsilo.Equals(wrapper) {
		return f.silo
	}
	return nil
}

type xsiloState struct {
	TotalSupply       *big.Int `json:"ts"`
	TotalAssets       *big.Int `json:"ta"`
	MinRedeemRatio    *big.Int `json:"mr"`
	MinRedeemDuration *big.Int `json:"mid"`
	MaxRedeemDuration *big.Int `json:"mad"`
	TotalAssets2      *big.Int `json:"ta2"`
}

func (s *xsiloState) deposit(amount *big.Int) *big.Int {
	r := new(big.Int).Mul(amount, s.TotalSupply)
	return r.Quo(r, s.TotalAssets2)
}

func (s *xsiloState) redeemSilo(amount *big.Int) *big.Int {
	ratioDiff := new(big.Int).Sub(MAX_REDEEM_RATIO, s.MinRedeemRatio)
	ratioNumerator := new(big.Int).Mul(new(big.Int).Neg(s.MinRedeemDuration), ratioDiff)
	ratioDenominator := new(big.Int).Sub(s.MaxRedeemDuration, s.MinRedeemDuration)
	ratio := new(big.Int).Div(ratioNumerator, ratioDenominator)
	ratio = new(big.Int).Add(s.MinRedeemRatio, ratio)

	xSiloAfterVesting := new(big.Int).Quo(new(big.Int).Mul(amount, ratio), _PRECISION)

	r := new(big.Int).Mul(xSiloAfterVesting, s.TotalAssets)
	return r.Quo(r, s.TotalSupply)
}

type xsiloProtocol struct {
	protocol.BaseStatefulProtocol[xsiloState]

	silo  token.Token
	xsilo token.Token
}

func (p *xsiloProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &xsiloState{
		TotalSupply:       raws[0].(*big.Int),
		TotalAssets:       new(big.Int).Add(raws[1].(*big.Int), constants.BigOne),
		MinRedeemRatio:    raws[2].(*big.Int),
		MinRedeemDuration: raws[3].(*big.Int),
		MaxRedeemDuration: raws[4].(*big.Int),
		TotalAssets2:      new(big.Int).Add(raws[5].(*big.Int), constants.BigOne),
	}
}

func (p *xsiloProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	mc2 := multicall.NewContract(p.silo.Address(), abis.Erc20Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
		mc.Call("minRedeemRatio"),
		mc.Call("minRedeemDuration"),
		mc.Call("maxRedeemDuration"),
		mc2.Call("balanceOf", p.Address()),
	}
}

func (p *xsiloProtocol) Supports(t token.Token) bool {
	return p.silo.Equals(t) || p.xsilo.Equals(t)
}

func (p *xsiloProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(170_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.silo.Equals(from) {
			output = state.deposit(input)
		} else {
			output = state.redeemSilo(input)
		}
		return output, gas, nil
	}
}

func (p *xsiloProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	if p.silo.Equals(from) {
		data, _ := p.Abi.Pack("deposit", amount, b.Request.Caller)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		data, _ := p.Abi.Pack("redeemSilo", amount, constants.BigZero)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
