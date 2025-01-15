package staking

import (
	"math/big"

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

var (
	currencyKey = common.HexToHash("0x7355534400000000000000000000000000000000000000000000000000000000")
	UNIT17      = constants.BigPows[17]
	UNIT        = constants.BigPows[18]
)

type SUSDProtocolFactory struct {
	protocol.BaseFactory

	usdc18       token.Token
	sUSDC        token.Token
	systemStatus common.Address
	exchangeRate common.Address
	s            *sUSDProtocol
}

func NewSUSDProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool, systemStatus, exchangeRate common.Address, usdc18, sUSDC token.Token) protocol.Factory {
	f := &SUSDProtocolFactory{usdc18: usdc18, sUSDC: sUSDC, systemStatus: systemStatus, exchangeRate: exchangeRate}
	f.EnsureBaseFactory(ctx, pool, name)
	f.Flgs.Wrapping = true

	s := &sUSDProtocol{usdc18: usdc18, sUSDC: sUSDC}
	s.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, nil)
	s.EnsureBaseProtocol(f, pool)
	s.Flgs.Slipless = true
	s.Abi = abis.Get(staking.SUSDABI)
	f.s = s

	return f
}

func (f *SUSDProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.usdc18.Equals(to) && f.sUSDC.Equals(from)) || (f.usdc18.Equals(from) && f.sUSDC.Equals(to)) {
		return []protocol.Protocol{f.s}
	}
	return nil
}

func (f *SUSDProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.sUSDC.Equals(wrapper) {
		return f.usdc18
	}
	return nil
}

type sUSDState struct {
	SystemActive      bool     `json:"sa"`
	IssuanceActive    bool     `json:"ia"`
	RateIsInvalid     bool     `json:"ri"`
	Capacity          *big.Int `json:"c"`
	MintFeeRate       *big.Int `json:"mfr"`
	TotalIssuedSynths *big.Int `json:"tis"`
	TargetSynthIssued *big.Int `json:"tsi"`
	BurnFeeRate       *big.Int `json:"bfr"`
}

type sUSDProtocol struct {
	protocol.BaseStatefulProtocol[sUSDState]

	usdc18 token.Token
	sUSDC  token.Token
}

func (p *sUSDProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s0 := raws[0].([]any)
	s1 := raws[1].([]any)
	return &sUSDState{
		SystemActive:      s0[0].(bool),
		IssuanceActive:    s1[0].(bool),
		RateIsInvalid:     raws[2].(bool),
		Capacity:          raws[3].(*big.Int),
		MintFeeRate:       raws[4].(*big.Int),
		TotalIssuedSynths: raws[5].(*big.Int),
		TargetSynthIssued: raws[6].(*big.Int),
		BurnFeeRate:       raws[7].(*big.Int),
	}
}

func (p *sUSDProtocol) Calls() []*multicall.ContractCall {
	systemStatusC := multicall.NewContract(p.Factory().(*SUSDProtocolFactory).systemStatus, p.Abi)
	exchangeRateC := multicall.NewContract(p.Factory().(*SUSDProtocolFactory).exchangeRate, p.Abi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		systemStatusC.Call("systemSuspension"),
		systemStatusC.Call("issuanceSuspension"),
		exchangeRateC.Call("rateIsInvalid", currencyKey),
		mc.Call("capacity"),
		mc.Call("mintFeeRate"),
		mc.Call("totalIssuedSynths"),
		mc.Call("targetSynthIssued"),
		mc.Call("burnFeeRate"),
	}
}

func (p *sUSDProtocol) Supports(t token.Token) bool {
	return p.usdc18.Equals(t) || p.sUSDC.Equals(t)
}

func (p *sUSDProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(90_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if state.SystemActive || state.IssuanceActive || state.RateIsInvalid {
			return constants.BigZero, gas, nil
		} else {
			output := new(big.Int).Set(input)
			if p.usdc18.Equals(from) {
				if state.Capacity.Cmp(input) < 0 {
					output = state.Capacity
				}
				r := new(big.Int).Set(state.MintFeeRate)
				if r.Cmp(constants.BigZero) < 0 {
					output = output.Div(output.Mul(output, r.Neg(r)), UNIT17)
				} else {
					output = output.Div(output.Mul(output, r), UNIT17).Neg(output)
				}
				output = output.Add(output, input)
			} else {
				if state.TotalIssuedSynths.Cmp(constants.BigZero) <= 0 {
					output = constants.BigZero
				} else {
					r := new(big.Int).Set(state.BurnFeeRate)
					targetSynthIssued := new(big.Int).Set(state.TargetSynthIssued)
					burnAmount := new(big.Int).Set(input)
					if r.Cmp(constants.BigZero) < 0 {
						burnFee := new(big.Int).Div(targetSynthIssued.Mul(targetSynthIssued, r.Neg(r)), UNIT17)
						if state.TargetSynthIssued.Cmp(input) < 0 {
							burnAmount = new(big.Int).Sub(state.TargetSynthIssued, burnFee)
						}
						y := new(big.Int).Sub(UNIT, state.BurnFeeRate)
						output = burnAmount.Div(burnAmount.Mul(burnAmount, y), UNIT)
					} else {
						burnFee := new(big.Int).Div(targetSynthIssued.Mul(targetSynthIssued, r), UNIT17)
						tb := new(big.Int).Add(state.TargetSynthIssued, burnFee)
						if tb.Cmp(input) < 0 {
							burnAmount = tb
						}
						y := new(big.Int).Add(UNIT, state.BurnFeeRate)
						output = burnAmount.Div(burnAmount.Mul(burnAmount, UNIT), y)
					}
				}

			}
			return output, gas, nil
		}

	}
}

func (p *sUSDProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if p.usdc18.Equals(from) {
		data, _ = p.Abi.Pack("mint", amount)
	} else {
		data, _ = p.Abi.Pack("burn", amount)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
