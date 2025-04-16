package api

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	tokenPermissionTypeHash = common.HexToHash("0x618358ac3db8dc274f0cd8829da7e234bd48cd73c4a740aede1adec9846d06a1")
	permitTransferTypeHash  = common.HexToHash("0x939c21a48a8dbe3a9a2404a1d46691e4d39f6583d6ec6b35714604c986d80106")
)

type Permit2Request struct {
	ChainId   chain.ChainId
	Token     token.Token
	Amount    *big.Int
	Nonce     *big.Int
	Deadline  *big.Int
	Owner     common.Address
	Signature string
}

func (r *Permit2Request) Hash() (hash []byte, err error) {
	m := abis.Permit2Abi.Methods["permitTransferFrom"]
	arg := m.Inputs[0]
	args := abi.Arguments{
		{Type: abis.Bytes32Type},
		{Type: *arg.Type.TupleElems[0]},
	}
	if hash, err = args.Pack(tokenPermissionTypeHash, uniswap.ISignatureTransferTokenPermissions{
		Token:  r.Token.Address(),
		Amount: r.Amount,
	}); err != nil {
		return
	}
	hash = crypto.Keccak256(hash)

	conf, _ := config.Chain(r.ChainId.Name())
	args = abi.Arguments{
		{Type: abis.Bytes32Type},
		{Type: abis.Bytes32Type},
		{Type: abis.AddressType},
		{Type: abis.Uint256Type},
		{Type: abis.Uint256Type},
	}
	if hash, err = args.Pack(
		permitTransferTypeHash,
		common.BytesToHash(hash),
		common.HexToAddress(conf.ExchangeContract),
		r.Nonce,
		r.Deadline,
	); err != nil {
		return
	}
	hash = crypto.Keccak256(hash)

	hash = crypto.Keccak256([]byte{0x19, 0x01}, r.ChainId.Permit2DomainSeparator(), hash)
	return
}

func (r *Permit2Request) Permit() ([]byte, error) {
	if r.Signature == "" {
		return []byte{}, nil
	}
	signature, err := hexutil.Decode(r.Signature)
	if err != nil {
		return nil, err
	}
	return abis.Permit2Abi.Pack(
		"permitTransferFrom",
		uniswap.ISignatureTransferPermitTransferFrom{
			Permitted: uniswap.ISignatureTransferTokenPermissions{
				Token:  r.Token.Address(),
				Amount: r.Amount,
			},
			Nonce:    r.Nonce,
			Deadline: r.Deadline,
		},
		uniswap.ISignatureTransferSignatureTransferDetails{
			To:              constants.ZeroAddress, // populate later
			RequestedAmount: r.Amount,
		},
		r.Owner,
		signature,
	)
}

type Permit2 struct {
	ChainId  chain.ChainId `json:"chainId"`
	Deadline int64         `json:"deadline"`
	Hash     string        `json:"hash"`
	Permit   string        `json:"permit"`
}
