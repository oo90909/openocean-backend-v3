package wrapper

import (
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
)

type AaveProtocolFactory struct {
	protocol.BaseWrappingFactory

	ctx  protocol.Context
	name name.ProtocolName
}

func (f *AaveProtocolFactory) Context() protocol.Context {
	return f.ctx
}

func (f *AaveProtocolFactory) ChainId() chain.ChainId {
	return f.ctx.ChainId()
}

func (f *AaveProtocolFactory) Id() string {
	return ""
}

func (f *AaveProtocolFactory) ProtocolName() string {
	return string(f.name)
}
