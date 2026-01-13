package staking

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/staking"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type StrataProtocolFactory struct {
	*OethWrapperFactory
	isBuy bool
}

func NewStrataProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token, isBuy bool) protocol.Factory {
	f := &StrataProtocolFactory{
		OethWrapperFactory: &OethWrapperFactory{asset: asset, wrapper: wrapper},
		isBuy:              isBuy,
	}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	p := &oethWrapper{asset: asset, wrapper: wrapper}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	p.EnsureBaseProtocol(f, wrapper.Address())
	p.Abi = abis.Get(staking.WoethABI)
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	p.Flgs.Sendable = true
	f.w = &strataWrapper{p}

	return f
}

func (f *StrataProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(from) && f.wrapper.Equals(to)) || (f.isBuy && f.asset.Equals(to) && f.wrapper.Equals(from)) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

type strataWrapper struct {
	*oethWrapper
}

func (p *strataWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
	}
}
