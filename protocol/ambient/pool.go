package ambient

import (
	"math/big"

	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
)

type ambientProtocol struct {
	protocol.BaseStatefulProtocol[ambientState]

	base  token.Token
	quote token.Token
	index *big.Int
}

func (p *ambientProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *ambientProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	return nil
}

func (p *ambientProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {

}

func (p *ambientProtocol) Identifier() string {
	return p.Factory().(*AmbientProtocolFactory).identifier(p.base, p.quote, p.index)
}
