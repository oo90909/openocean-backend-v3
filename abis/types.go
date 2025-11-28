package abis

import (
	"bytes"
	"strings"

	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
	"github.com/KyberNetwork/int256"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/holiman/uint256"
)

type (
	Uint256 = uint256.Int
	Int256  = int256.Int
)

var (
	AddressType    = MustNewType("address", "", nil)
	BoolType       = MustNewType("bool", "", nil)
	BytesType      = MustNewType("bytes", "", nil)
	Bytes32Type    = MustNewType("bytes32", "", nil)
	Uint8Type      = MustNewType("uint8", "", nil)
	Uint24Type     = MustNewType("uint24", "", nil)
	Uint256Type    = MustNewType("uint256", "", nil)
	BytesArrayType = MustNewType("bytes[]", "", nil)
	Uint128Type    = MustNewType("uint128", "", nil)
)

var (
	Erc20Abi        = Get(erc20.ERC20ABI)
	CallerAbi       = Get(openocean.OpenOceanCallerABI)
	ExchangeAbi     = Get(openocean.OpenOceanExchangeABI)
	ArbitrageAbi    = Get(openocean.ArbitrageExchangeABI)
	Permit2Abi      = Get(uniswap.Permit2ABI)
	ChainlinkAbi, _ = abi.JSON(strings.NewReader(`[
        {
            "inputs": [],
            "name": "latestAnswer",
            "outputs": [
                {
                    "internalType": "int256",
                    "name": "",
                    "type": "int256"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        },
        {
            "inputs": [],
            "name": "aggregator",
            "outputs": [
                {
                    "internalType": "address",
                    "name": "",
                    "type": "address"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        },
        {
            "inputs": [],
            "name": "decimals",
            "outputs": [
                {
                    "internalType": "uint8",
                    "name": "",
                    "type": "uint8"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        },
        {
            "inputs": [],
            "name": "pyth",
            "outputs": [
                {
                    "internalType": "address",
                    "name": "",
                    "type": "address"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        }
    ]`))
)

func MustNewType(t string, internalType string, components []abi.ArgumentMarshaling) (typ abi.Type) {
	var err error
	if typ, err = abi.NewType(t, internalType, components); err != nil {
		panic(err)
	}
	return
}

func EncodePacked(args ...[]byte) []byte {
	return bytes.Join(args, nil)
}

func Encode(types []abi.Type, args ...interface{}) (data []byte) {
	arguments := make(abi.Arguments, len(types))
	for i, t := range types {
		arguments[i] = abi.Argument{Type: t}
	}
	data, err := arguments.Pack(args...)
	if err != nil {
		panic(err)
	}
	return
}
