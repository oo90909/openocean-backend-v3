package token

import (
	"sync"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

type ether struct {
	chainId chain.ChainId
	hex     string
}

func (e *ether) Native() bool {
	return true
}

func (e *ether) ChainId() chain.ChainId {
	return e.chainId
}

func (e *ether) Decimals() uint8 {
	return 18
}

func (e *ether) Symbol() string {
	if value, ok := nativeSymbolAndNames[e.chainId]; ok {
		return value[0]
	}
	return "ETH"
}

func (e *ether) Name() string {
	if value, ok := nativeSymbolAndNames[e.chainId]; ok {
		return value[1]
	}
	return "Ether"
}

func (e *ether) Address() common.Address {
	return e.chainId.NativeAddress()
}

func (e *ether) Hex() string {
	return e.hex
}

func (e *ether) SortsBefore(other Token) bool {
	return e.Address().Cmp(other.Address()) < 0
}

func (e *ether) Equals(other Token) bool {
	return e == other
}

func (e *ether) Wrapped() Token {
	return nativeWrappers[e.chainId]
}

func (e *ether) Blank() bool {
	return false
}

func (e *ether) Stable() bool {
	return false
}

func (e *ether) GraphId() int64 {
	return 0
}

var etherCache sync.Map

func EtherOnChain(chainId chain.ChainId) Token {
	if cached, ok := etherCache.Load(chainId); ok {
		return cached.(*ether)
	}
	stored, _ := etherCache.LoadOrStore(chainId, &ether{
		chainId: chainId,
		hex:     chainId.NativeAddress().Hex(),
	})
	return stored.(*ether)
}

func NativeAndWrapper(a, b Token) bool {
	return (a.Native() && b.Equals(a.Wrapped())) || (b.Native() && a.Equals(b.Wrapped()))
}

func NativeAs(t Token, address common.Address) Token {
	if t.Native() {
		r := &token{
			chainId:  t.ChainId(),
			address:  address,
			decimals: t.Decimals(),
			symbol:   t.Symbol(),
			name:     t.Name(),
		}
		switch address {
		case constants.EthAddress:
			r.hex = constants.EthAddressHex
		case constants.ZeroAddress:
			r.hex = constants.ZeroAddressHex
		default:
			r.hex = address.Hex()
		}
		return r
	}
	return t
}

func NativeAsHex(t Token, address common.Address) string {
	if t.Native() {
		switch address {
		case constants.EthAddress:
			return constants.EthAddressHex
		case constants.ZeroAddress:
			return constants.ZeroAddressHex
		default:
			return address.Hex()
		}
	}
	return t.Hex()
}
