package izumi

import (
	"math/big"
	"strings"
	"testing"
	"time"

	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/testsuite"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var quoterAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "tokenX",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "tokenY",
                "type": "address"
            },
            {
                "internalType": "uint24",
                "name": "fee",
                "type": "uint24"
            },
            {
                "internalType": "uint128",
                "name": "amount",
                "type": "uint128"
            },
            {
                "internalType": "int24",
                "name": "lowPt",
                "type": "int24"
            }
        ],
        "name": "swapX2Y",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "amountY",
                "type": "uint256"
            },
            {
                "internalType": "int24",
                "name": "finalPoint",
                "type": "int24"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    },
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "tokenX",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "tokenY",
                "type": "address"
            },
            {
                "internalType": "uint24",
                "name": "fee",
                "type": "uint24"
            },
            {
                "internalType": "uint128",
                "name": "amount",
                "type": "uint128"
            },
            {
                "internalType": "int24",
                "name": "highPt",
                "type": "int24"
            }
        ],
        "name": "swapY2X",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "amountX",
                "type": "uint256"
            },
            {
                "internalType": "int24",
                "name": "finalPoint",
                "type": "int24"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

func TestIzumiPoolMint(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Arbitrum)

	ctx.MustRegisterFactory(NewIzumiProtocolFactory(
		ctx,
		name.IzumiNewArb,
		common.HexToAddress("0xCFD8A067e1fa03474e79Be646c5f6b6A27847399"),
		common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
		DefaultFees,
	))

	arb := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x912CE59144191C1204E64559FE8253a0e49E6548"), 18)
	usdc := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFF970A61A04b1cA14834A43f5dE4533eBDDB5CC8"), 6)
	amount, _ := new(big.Int).SetString("1000000000000000000", 10)
	pool := common.HexToAddress("0x3807A821B39F688d6F798afF9b2840d697f81815")

	from := arb
	to := usdc
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	quoter := common.HexToAddress("0x96539F87cA176c9f6180d65Bc4c10fca264aE4A5")
	calldata, _ := quoterAbi.Pack("swapX2Y", arb.Address(), usdc.Address(), big.NewInt(400), amount, big.NewInt(-799999))
	po.CallMsg = ethereum.CallMsg{To: &quoter, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := quoterAbi.Unpack("swapX2Y", res)
		return u[0], err
	}

	err := po.Verify(t, 173619867, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIzumiPoolBurn(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Arbitrum)

	ctx.MustRegisterFactory(NewIzumiProtocolFactory(
		ctx,
		name.IzumiNewArb,
		common.HexToAddress("0xCFD8A067e1fa03474e79Be646c5f6b6A27847399"),
		common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
		DefaultFees,
	))

	arb := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x912CE59144191C1204E64559FE8253a0e49E6548"), 18)
	usdc := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFF970A61A04b1cA14834A43f5dE4533eBDDB5CC8"), 6)
	amount, _ := new(big.Int).SetString("100000000", 10)
	pool := common.HexToAddress("0x3807A821B39F688d6F798afF9b2840d697f81815")

	from := usdc
	to := arb
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	quoter := common.HexToAddress("0x96539F87cA176c9f6180d65Bc4c10fca264aE4A5")
	calldata, _ := quoterAbi.Pack("swapY2X", arb.Address(), usdc.Address(), big.NewInt(400), amount, big.NewInt(799999))
	po.CallMsg = ethereum.CallMsg{To: &quoter, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := quoterAbi.Unpack("swapY2X", res)
		return u[0], err
	}

	err := po.Verify(t, 193714607, 3, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIzumiPoolSwap(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Arbitrum)

	ctx.MustRegisterFactory(NewIzumiProtocolFactory(
		ctx,
		name.IzumiNewArb,
		common.HexToAddress("0xCFD8A067e1fa03474e79Be646c5f6b6A27847399"),
		common.HexToAddress("0x04954F93D189c9aFB6E09c47a55d9A124537aB08"),
		DefaultFees,
	))

	arb := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x912CE59144191C1204E64559FE8253a0e49E6548"), 18)
	usdc := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xFF970A61A04b1cA14834A43f5dE4533eBDDB5CC8"), 6)
	amount, _ := new(big.Int).SetString("100000000", 10)
	pool := common.HexToAddress("0x3807A821B39F688d6F798afF9b2840d697f81815")

	from := usdc
	to := arb
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	quoter := common.HexToAddress("0x96539F87cA176c9f6180d65Bc4c10fca264aE4A5")
	calldata, _ := quoterAbi.Pack("swapY2X", arb.Address(), usdc.Address(), big.NewInt(400), amount, big.NewInt(799999))
	po.CallMsg = ethereum.CallMsg{To: &quoter, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := quoterAbi.Unpack("swapY2X", res)
		return u[0], err
	}

	err := po.Verify(t, 191994885, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
