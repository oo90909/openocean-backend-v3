package staking

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/lido"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type LidoStakingProtocolFactory struct {
	protocol.BaseFactory

	asset    token.Token
	stake    token.Token
	wrapper  token.Token
	protocol protocol.Protocol
}

func NewLidoStakingProtocolFactory(ctx protocol.Context, name name.ProtocolName, stake, wrapper token.Token) *LidoStakingProtocolFactory {
	f := &LidoStakingProtocolFactory{asset: token.EtherOnChain(ctx.ChainId()), stake: stake, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, stake.Address(), name)

	p := &lidoStakingProtocol{stake: stake, wrapper: wrapper}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{stake.Address()}, nil)
	p.EnsureBaseProtocol(f, stake.Address())
	p.Abi = abis.Get(lido.LidoStakingABI)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	f.protocol = p

	return f
}

func (f *LidoStakingProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if !f.asset.Equals(from) {
		return nil
	}
	if to.Equals(f.stake) || to.Equals(f.wrapper) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

type lidoStakingProtocol struct {
	protocol.BaseStatefulProtocol[big.Int]

	stake   token.Token
	wrapper token.Token
}

func (p *lidoStakingProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return raws[0].(*big.Int)
}

func (p *lidoStakingProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{mc.Call("getSharesByPooledEth", constants.BigPows[18])}
}

func (p *lidoStakingProtocol) Supports(t token.Token) bool {
	return token.EtherOnChain(p.ChainId()).Equals(t) || p.stake.Equals(t) || p.wrapper.Equals(t)
}

func (p *lidoStakingProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	rate := p.State(blockNumber)
	if rate == nil {
		return nil
	}
	gas := big.NewInt(80_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Mul(input, rate)
		return output.Div(output, constants.BigPows[18]), gas, nil
	}
}

func (p *lidoStakingProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var call openocean.IOpenOceanCallerCallDescription
	if to.Equals(p.stake) {
		data, _ := p.Abi.Pack("submit", common.HexToAddress("0x0eeDCBB41FA4AFB539Bfd33184fC84fC52af6889"))
		call = b.BuildCallWithTargetAndValue(data, p.stake.Address(), amount)
	} else {
		call = b.BuildCallWithTargetAndValue([]byte{}, p.wrapper.Address(), amount)
	}

	if b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, constants.BigZero)
	}
}

func NewLidoMaticProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, stake token.Token) *LidoStakingProtocolFactory {
	f := &LidoStakingProtocolFactory{asset: asset, stake: stake}
	f.EnsureBaseFactory(ctx, stake.Address(), name)

	p := &lidoMatickProtocol{asset: asset, stake: stake}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{stake.Address()}, nil)
	p.EnsureBaseProtocol(f, stake.Address())
	p.Abi = abis.Get(lido.LidoMaticABI)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	f.protocol = p

	return f
}

type lidoMatickProtocol struct {
	protocol.BaseStatefulProtocol[big.Int]

	asset token.Token
	stake token.Token
}

func (p *lidoMatickProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	rate := new(big.Int).Mul(raws[0].(*big.Int), constants.BigPows[18])
	return rate.Div(rate, raws[1].(*big.Int))
}

func (p *lidoMatickProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("getTotalPooledMatic"),
	}
}

func (p *lidoMatickProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.stake.Equals(t)
}

func (p *lidoMatickProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	rate := p.State(blockNumber)
	if rate == nil {
		return nil
	}
	gas := big.NewInt(80_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Mul(input, rate)
		return output.Div(output, constants.BigPows[18]), gas, nil
	}
}

func (p *lidoMatickProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("submit", amount, common.HexToAddress("0x0eeDCBB41FA4AFB539Bfd33184fC84fC52af6889"))
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
