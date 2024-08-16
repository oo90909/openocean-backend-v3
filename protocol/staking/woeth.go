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

type WoethProtocolFactory struct {
	protocol.BaseFactory

	oeth        token.Token
	woeth       token.Token
	wrapperOeth protocol.Protocol
}

func NewWoethProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, oeth, woeth token.Token) protocol.Factory {
	f := &WoethProtocolFactory{oeth: oeth, woeth: woeth}
	f.EnsureBaseFactory(ctx, pool, name)
	f.Flgs.Wrapping = true

	wrapperOeth := &WoethProtocol{oeth: oeth, woeth: woeth}
	wrapperOeth.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, nil)
	wrapperOeth.EnsureBaseProtocol(f, pool)
	wrapperOeth.Abi = abis.Get(staking.WoethABI)
	wrapperOeth.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(time.Minute)
	wrapperOeth.Flgs.Sendable = true
	f.wrapperOeth = wrapperOeth

	return f
}

func (f *WoethProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (from.Equals(f.oeth) && to.Equals(f.woeth)) || (from.Equals(f.woeth) && to.Equals(f.oeth)) {
		return []protocol.Protocol{f.wrapperOeth}
	}
	return nil
}

type woethState struct {
	Supply      *big.Int `json:"s"`
	TotalAssets *big.Int `json:"ta"`
}

type WoethProtocol struct {
	protocol.BaseStatefulProtocol[woethState]
	oeth  token.Token
	woeth token.Token
}

func (p *WoethProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &woethState{
		Supply:      raws[0].(*big.Int),
		TotalAssets: raws[1].(*big.Int),
	}
}

func (p *WoethProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
	}
}

func (p *WoethProtocol) Supports(t token.Token) bool {
	return p.oeth.Equals(t) || p.woeth.Equals(t)
}

func (p *WoethProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(80_000)
	woeth := from.Address() == p.Address()
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output = constants.BigZero
		supply := state.Supply
		if supply == constants.BigZero {
			output = new(big.Int).Div(new(big.Int).Mul(input, constants.BigPows[to.Decimals()]), constants.BigPows[from.Decimals()])
		} else {
			if woeth {
				output = new(big.Int).Div(new(big.Int).Mul(input, state.TotalAssets), supply)
			} else {
				output = new(big.Int).Div(new(big.Int).Mul(input, supply), state.TotalAssets)
			}
		}
		return output, gas, nil
	}
}

func (p *WoethProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	woeth := from.Address() == p.Address()
	if woeth {
		data, _ = p.Abi.Pack("redeem", amount, receiver, receiver)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		data, _ = p.Abi.Pack("deposit", amount, receiver)

		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
