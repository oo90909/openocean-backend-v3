package curve

import (
	"fmt"
	"sync"

	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var allV1Protocols sync.Map

type StaticCurveV1ProtocolFactory struct {
	protocol.BaseFactory

	protocols map[string][]protocol.Protocol
}

func (f *StaticCurveV1ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *StaticCurveV1ProtocolFactory) Add(address common.Address, tokens ...token.Token) *StaticCurveV1ProtocolFactory {
	return f
}

type curveV1Protocol struct {
	protocol.BaseStatefulProtocol[*curveV1State]

	tokens []token.Token
}
