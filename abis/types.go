package abis

import (
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/openocean"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var (
	AddressType, _ = abi.NewType("address", "", nil)
	BoolType, _    = abi.NewType("bool", "", nil)
	BytesType, _   = abi.NewType("bytes", "", nil)
	Uint24Type, _  = abi.NewType("uint24", "", nil)
)

var (
	Erc20Abi    = Get(erc20.ERC20ABI)
	CallerAbi   = Get(openocean.OpenOceanCallerABI)
	ExchangeAbi = Get(openocean.OpenOceanExchangeABI)
)
