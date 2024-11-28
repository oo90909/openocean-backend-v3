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

type DaiUsdsConverterProtocolFactory struct {
	protocol.BaseFactory

	dai  token.Token
	usds token.Token
	p    protocol.Protocol
}

func NewDaiUsdsConverterProtocolFactory(ctx protocol.Context, name name.ProtocolName, daiUsdsConverter common.Address, dai, usds token.Token) *DaiUsdsConverterProtocolFactory {
	f := &DaiUsdsConverterProtocolFactory{dai: dai, usds: usds}
	f.EnsureBaseFactory(ctx, daiUsdsConverter, name)

	p := &daiUsdsConverterProtocol{dai: dai, usds: usds}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{daiUsdsConverter}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
	p.EnsureBaseProtocol(f, daiUsdsConverter)
	p.Flgs.Sendable = true
	p.Flgs.Slipless = true
	p.Abi = abis.Get(psm.DaiUsdsConverterABI)
	f.p = p

	return f
}

func (f *DaiUsdsConverterProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.dai.Equals(from) && f.usds.Equals(to)) || (f.dai.Equals(to) && f.usds.Equals(from)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}
