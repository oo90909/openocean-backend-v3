package staking

import (
	"fmt"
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
	"github.com/holiman/uint256"
)

type StrataUsdeProtocolFactory struct {
	protocol.BaseFactory

	asset   token.Token
	wrapper token.Token
	w       protocol.Protocol
}

func NewStrataUsdeProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token, cdo common.Address, isJrt bool) protocol.Factory {
	f := &StrataUsdeProtocolFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.EnsureBaseFactoryWithId(ctx, wrapper.Address(), name, fmt.Sprintf("%s-%s", asset.Address().Hex(), wrapper.Address().Hex()))
	f.Flgs.Wrapping = true

	w := &usdeWrapper{asset: asset, wrapper: wrapper, cdo: cdo, isJrt: isJrt}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocolWithId(f, f.wrapper.Address(), fmt.Sprintf("%s-%s", f.asset.Address().Hex(), f.wrapper.Address().Hex()))
	w.Abi = abis.Get(staking.StrataTrancheABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = w

	return f
}

func (f *StrataUsdeProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(to) && f.wrapper.Equals(from)) || (f.asset.Equals(from) && f.wrapper.Equals(to)) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

func (f *StrataUsdeProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.wrapper.Equals(wrapper) {
		return f.asset
	}
	return nil
}

type usdeState struct {
	Supply      *big.Int `json:"s"`
	Assets      *big.Int `json:"a"`
	AssetSupply *big.Int `json:"ss"`
	AssetAssets *big.Int `json:"sa"`
	ExitFee     *big.Int `json:"ef"`
}

func (s *usdeState) deposit(amount *abis.Uint256) *big.Int {
	input := new(abis.Uint256).Mul(amount, uint256.MustFromBig(s.AssetAssets))
	input.Div(input, uint256.MustFromBig(s.AssetSupply))
	r := new(abis.Uint256).Mul(input, uint256.MustFromBig(s.Supply))
	return r.Div(r, uint256.MustFromBig(s.Assets)).ToBig()
}

func (s *usdeState) redeem(amount *abis.Uint256) *big.Int {
	fee := new(abis.Uint256).Mul(amount, uint256.MustFromBig(s.ExitFee))
	fee.Div(fee, constants.U256Pows[18])
	input := new(abis.Uint256).Sub(amount, fee)
	input.Mul(input, uint256.MustFromBig(s.Assets))
	input.Div(input, uint256.MustFromBig(s.Supply))

	r := new(abis.Uint256).Mul(input, uint256.MustFromBig(s.AssetSupply))
	return r.Div(r, uint256.MustFromBig(s.AssetAssets)).ToBig()
}

type usdeWrapper struct {
	protocol.BaseStatefulProtocol[usdeState]

	asset   token.Token
	wrapper token.Token
	cdo     common.Address
	isJrt   bool
}

func (p *usdeWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &usdeState{
		Supply:      new(big.Int).Add(raws[0].(*big.Int), constants.BigOne),
		Assets:      new(big.Int).Add(raws[1].(*big.Int), constants.BigOne),
		AssetSupply: new(big.Int).Add(raws[2].(*big.Int), constants.BigOne),
		AssetAssets: new(big.Int).Add(raws[3].(*big.Int), constants.BigOne),
		ExitFee:     raws[4].(*big.Int),
	}
}

func (p *usdeWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), abis.Get(staking.WoethABI))
	ac := multicall.NewContract(p.asset.Address(), abis.Get(staking.WoethABI))
	calls := []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
		ac.Call("totalSupply"),
		ac.Call("totalAssets"),
	}
	cdoc := multicall.NewContract(p.cdo, p.Abi)
	if p.isJrt {
		calls = append(calls, cdoc.Call("exitFeeJrt"))
	} else {
		calls = append(calls, cdoc.Call("exitFeeSrt"))
	}
	return calls
}

func (p *usdeWrapper) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *usdeWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(750_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		amountIn := uint256.MustFromBig(input)
		if p.asset.Equals(from) {
			output = state.deposit(amountIn)
		} else {
			output = state.redeem(amountIn)
		}
		return output, gas, nil
	}
}

func (p *usdeWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	if p.asset.Equals(from) {
		data, _ := p.Abi.Pack("deposit", from.Address(), amount, receiver)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4 + 32)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		data, _ := p.Abi.Pack("redeem", to.Address(), amount, receiver, b.Request.Caller)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4 + 32)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
