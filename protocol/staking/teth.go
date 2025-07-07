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

var routerAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "_asset",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "_amount",
                "type": "uint256"
            }
        ],
        "name": "deposit",
        "outputs": [],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

type TEthProtocolFactory struct {
	*OethWrapperFactory
}

func NewTEthProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token, address common.Address) protocol.Factory {
	f := &OethWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Wrapping = true

	w := &oethWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Abi = abis.Get(staking.WoethABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = &tethProtocol{w}

	return &TEthProtocolFactory{f}
}

func (f *TEthProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.asset.Equals(from) && f.wrapper.Equals(to) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

type tethProtocol struct {
	*oethWrapper
}

// func (p *tethProtocol) NormalizeState(raw any, blockNumber uint64) any {
// 	raws := raw.([]any)
// 	return &woethState{
// 		Supply: new(big.Int).Add(raws[0].(*big.Int), constants.BigOne),
// 		Assets: new(big.Int).Add(raws[1].(*big.Int), constants.BigOne),
// 	}
// }

func (p *tethProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	router := common.HexToAddress(p.Factory().Id())
	if p.asset.Equals(from) {
		data, _ := routerAbi.Pack("deposit", from.Address(), amount)
		call := b.BuildCallWithTarget(data, router)
		bias := big.NewInt(4 + 32)
		approve, approveBias := b.SafeApproveCall(from, router, amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
