package staking

import (
	"math/big"
	"time"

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

type armState struct {
}

type armProtocol struct {
	protocol.BaseStatefulProtocol[armState]

	asset token.Token
	share token.Token
}

type armProtocolFactory struct {
	protocol.BaseFactory

	asset    token.Token
	share    token.Token
	protocol protocol.Protocol
}

func (f *armProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(from) && f.share.Equals(to)) || (f.share.Equals(from) && f.asset.Equals(to)) {
		return []protocol.Protocol{f.protocol}
	}
	return nil
}

func (p *armProtocol) Calls() []*multicall.ContractCall {
	return []*multicall.ContractCall{}
}

func NewarmProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, share token.Token) protocol.Factory {
	f := &armProtocolFactory{asset: asset, share: share}
	f.EnsureBaseFactory(ctx, share.Address(), name)
	p := &armProtocol{asset: asset, share: share}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{share.Address()}, nil)

	p.EnsureBaseProtocol(f, share.Address())
	p.Abi = &armAbi
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true
	f.protocol = p

	return f
}

func (p *armProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.share.Equals(t)
}

func (p *armProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {

	gas := big.NewInt(100000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		return output, gas, nil
	}
}

func (p *armProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	owner := b.Request.Caller

	receiver := p.Receiver(b, args)
	var data []byte
	if p.asset.Equals(from) {
		data, _ = armAbi.Pack("mint", amount, receiver)

	} else {
		data, _ = armAbi.Pack("withdraw", amount, receiver, owner)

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
