package psm

import (
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/psm"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type MkrSkyConverterProtocolFactory struct {
	protocol.BaseFactory

	mkr token.Token
	sky token.Token
	p   protocol.Protocol
}

func NewMkrSkyConverterProtocolFactory(ctx protocol.Context, name name.ProtocolName, mkrSkyConverter common.Address, mkr, sky token.Token) *MkrSkyConverterProtocolFactory {
	f := &MkrSkyConverterProtocolFactory{mkr: mkr, sky: sky}
	f.EnsureBaseFactory(ctx, mkrSkyConverter, name)

	p := &mkrSkyConverterProtocol{mkr: mkr, sky: sky}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{mkrSkyConverter}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
	p.EnsureBaseProtocol(f, mkrSkyConverter)
	p.Flgs.Sendable = true
	p.Flgs.Slipless = true
	p.Abi = abis.Get(psm.MkrSkyConverterABI)
	f.p = p

	return f
}

func (f *MkrSkyConverterProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.mkr.Equals(from) && f.sky.Equals(to)) || (f.mkr.Equals(to) && f.sky.Equals(from)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}
