package chain

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	typeHash = crypto.Keccak256([]byte("EIP712Domain(string name,uint256 chainId,address verifyingContract)"))
	hashName = crypto.Keccak256([]byte("Permit2"))

	permit2 = map[ChainId]string{
		Zksync: "0x0000000000225e31D15943971F47aD3022F714Fa",
	}
	permit2DomainSeparator = NewChainInstances(func(chainId ChainId) ([]byte, error) {
		p := chainId.Permit2()
		if p == constants.ZeroAddress {
			return nil, UnsupportedChainError(chainId)
		}
		args := abi.Arguments{
			{Type: abis.Bytes32Type},
			{Type: abis.Bytes32Type},
			{Type: abis.Uint256Type},
			{Type: abis.AddressType},
		}
		data, err := args.Pack(common.BytesToHash(typeHash), common.BytesToHash(hashName), new(big.Int).SetUint64(uint64(chainId)), p)
		if err != nil {
			return nil, err
		}
		return crypto.Keccak256(data), nil
	})
)

func (c ChainId) Permit2() common.Address {
	p, ok := permit2[c]
	if !ok {
		p = "0x000000000022D473030F116dDEE9F6B43aC78BA3" // default permit2 address
	}
	return common.HexToAddress(p)
}

func (c ChainId) Permit2DomainSeparator() []byte {
	return permit2DomainSeparator.InstanceOf(c)
}
