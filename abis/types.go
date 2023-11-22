package abis

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var (
	AddressType, _ = abi.NewType("address", "", nil)
	BoolType, _    = abi.NewType("bool", "", nil)
	BytesType, _   = abi.NewType("bytes", "", nil)
	Uint24Type, _  = abi.NewType("uint24", "", nil)
)
