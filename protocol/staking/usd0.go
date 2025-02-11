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

type Usd0PhrotocolFactory struct {
	protocol.BaseFactory

	usd0    token.Token
	usd0Add token.Token
	p       *usd0Protocol
}

func NewUsd0ProtocolFactory(ctx protocol.Context, name name.ProtocolName, usd0, usd0Add token.Token) protocol.Factory {
	f := &Usd0PhrotocolFactory{usd0: usd0, usd0Add: usd0Add}
	f.EnsureBaseFactory(ctx, usd0Add.Address(), name)
	f.Flgs.Wrapping = true

	p := &usd0Protocol{usd0: usd0, usd0Add: usd0Add}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{usd0Add.Address()}, nil)
	p.EnsureBaseProtocol(f, usd0Add.Address())
	p.Flgs.Slipless = true
	p.Abi = abis.Get(staking.Usd0ABI)
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	f.p = p

	return f
}

func (f *Usd0PhrotocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.usd0.Equals(to) && f.usd0Add.Equals(from)) || (f.usd0.Equals(from) && f.usd0Add.Equals(to)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

func (f *Usd0PhrotocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.usd0Add.Equals(wrapper) {
		return f.usd0
	}
	return nil
}

type usd0State struct {
	BondStart   *big.Int `json:"bs"`
	FloorPrice  *big.Int `json:"fp"`
	Usd0Balance *big.Int `json:"ub"`
}

type usd0Protocol struct {
	protocol.BaseStatefulProtocol[usd0State]

	usd0    token.Token
	usd0Add token.Token
}

func (p *usd0Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &usd0State{
		BondStart:   raws[0].(*big.Int),
		FloorPrice:  raws[1].(*big.Int),
		Usd0Balance: raws[2].(*big.Int),
	}
}

func (p *usd0Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getStartTime"),
		mc.Call("getFloorPrice"),
		multicall.NewContract(p.usd0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *usd0Protocol) Supports(t token.Token) bool {
	return p.usd0.Equals(t) || p.usd0Add.Equals(t)
}

func (p *usd0Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(120_000)
	blockTime := big.NewInt(time.Now().Unix())
	totalBondTimes := new(big.Int).Add(state.BondStart, big.NewInt(126_230_400))
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		if p.usd0.Equals(to) {
			if output.Cmp(state.Usd0Balance) > 0 || state.FloorPrice.Cmp(constants.BigZero) == 0 {
				output = constants.BigZero
			} else {
				output = output.Quo(output.Mul(output, state.FloorPrice), constants.BigPows[18])
			}
		} else if blockTime.Cmp(state.BondStart) < 0 || blockTime.Cmp(totalBondTimes) >= 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *usd0Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if p.usd0.Equals(from) {
		data, _ = p.Abi.Pack("mint", amount)
	} else {
		data, _ = p.Abi.Pack("unlockUsd0ppFloorPrice", amount)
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
