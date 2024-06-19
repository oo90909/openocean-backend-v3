package velocore

import (
	"fmt"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/velocore"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var lensAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
          {
            "internalType": "contract IPool",
            "name": "poolAddr",
            "type": "address"
          },
          {
            "internalType": "Token",
            "name": "token",
            "type": "bytes32"
          }
        ],
        "name": "getPoolBalance",
        "outputs": [
          {
            "internalType": "uint256",
            "name": "",
            "type": "uint256"
          }
        ],
        "stateMutability": "view",
        "type": "function"
      }
]`))

type VelocoreStableProtocolFactory struct {
	protocol.BaseFactory

	lens      common.Address
	protocols map[string][]protocol.Protocol
}

func NewVelocoreStableProtocolFactory(ctx protocol.Context, name name.ProtocolName, facet common.Address, lens common.Address) *VelocoreStableProtocolFactory {
	f := &VelocoreStableProtocolFactory{lens: lens, protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, facet, name)
	return f
}

func (f *VelocoreStableProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *VelocoreStableProtocolFactory) Add(address common.Address, tokens ...token.Token) *VelocoreStableProtocolFactory {
	f.add(address, tokens)
	return f
}

func (f *VelocoreStableProtocolFactory) add(address common.Address, tokens []token.Token) {
	p := &stableProtocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(velocore.VelocoreStablePoolABI)
	p.LogSubscriberConfig.Collaterals = []common.Address{f.Address} // facet address

	for i := 0; i < len(tokens); i++ {
		for j := i + 1; j < len(tokens); j++ {
			token0 := tokens[i]
			token1 := tokens[j]
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
			ps, ok := f.protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0)
			}
			ps = append(ps, p)
			f.protocols[pair] = ps
		}
	}
}
