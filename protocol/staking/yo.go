package staking

import (
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var yoVaultAbi, _ = abi.JSON(strings.NewReader(`[
{
		"inputs": [
			{
				"internalType": "uint256",
				"name": "shares",
				"type": "uint256"
			},
			{
				"internalType": "address",
				"name": "receiver",
				"type": "address"
			},
			{
				"internalType": "address",
				"name": "owner",
				"type": "address"
			}
		],
		"name": "requestRedeem",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "nonpayable",
		"type": "function"
	}
    	]`))

type YoWrapperFactory struct {
	*OethWrapperFactory
}

func NewYoWrapperFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token) protocol.Factory {
	f := &OethWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	w := &oethWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Abi = abis.Get(staking.WoethABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = &yoWrapper{w}

	return &YoWrapperFactory{f}
}

type yoWrapper struct {
	*oethWrapper
}

// func (p *yoWrapper) NormalizeState(raw any, blockNumber uint64) any {
// 	raws := raw.([]any)
// 	return &woethState{
// 		Supply: new(big.Int).Add(raws[0].(*big.Int), constants.BigOne),
// 		Assets: new(big.Int).Add(raws[1].(*big.Int), constants.BigOne),
// 	}
// }

func (p *yoWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	if p.asset.Equals(from) {
		data, _ := p.Abi.Pack("deposit", amount, receiver)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		data, _ := yoVaultAbi.Pack("requestRedeem", amount, receiver, b.Request.Caller)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
