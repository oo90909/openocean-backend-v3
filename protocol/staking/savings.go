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

type SavingsFactory struct {
	*OethWrapperFactory
}

func NewSavingsFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token, savings common.Address) protocol.Factory {
	f := &OethWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	w := &oethWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Abi = abis.Get(staking.WoethABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = &savingsWrapper{oethWrapper: w, savings: savings}

	return &SavingsFactory{f}
}

type savingsWrapper struct {
	*oethWrapper
	savings common.Address
}

func (p *savingsWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
		multicall.NewContract(p.asset.Address(), abis.Erc20Abi).Call("balanceOf", p.savings),
	}
}
