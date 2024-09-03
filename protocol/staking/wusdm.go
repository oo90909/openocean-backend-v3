package staking

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type UsdmWrapperFactory struct {
	*OethWrapperFactory
}

func NewUsdmWrapperFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token) protocol.Factory {
	f := &OethWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, wrapper.Address(), name)
	f.Flgs.Wrapping = true

	w := &oethWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Abi = abis.Get(staking.WoethABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = &usdmWrapper{w}

	return &UsdmWrapperFactory{f}
}

type usdmWrapper struct {
	*oethWrapper
}

func (p *usdmWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &woethState{
		Supply: new(big.Int).Add(raws[0].(*big.Int), constants.BigOne),
		Assets: new(big.Int).Add(raws[1].(*big.Int), constants.BigOne),
	}
}
