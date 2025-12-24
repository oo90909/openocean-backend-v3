package staking

import (
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var gMonABI, _ = abi.JSON(strings.NewReader(`[
    {
		"inputs": [
			{
				"internalType": "address",
				"name": "receiver",
				"type": "address"
			},
			{
				"internalType": "uint256",
				"name": "referralId",
				"type": "uint256"
			}
		],
		"name": "depositMON",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "shares",
				"type": "uint256"
			}
		],
		"stateMutability": "payable",
		"type": "function"
	}]`))

type GMonProtocolFactory struct {
	*OethWrapperFactory
}

func NewGMonProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token) protocol.Factory {
	f := &OethWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	w := &oethWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Abi = abis.Get(staking.WoethABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = &gMonProtocol{w}

	return &GMonProtocolFactory{f}
}

func (f *GMonProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() && f.wrapper.Equals(to) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

type gMonProtocol struct {
	*oethWrapper
}

func (p *gMonProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
	}
	return calls
}

func (p *gMonProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	if from.Native() {
		data, _ := gMonABI.Pack("depositMON", receiver, constants.BigZero)
		call := b.BuildCallWithTargetAndValue(data, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	}
}
