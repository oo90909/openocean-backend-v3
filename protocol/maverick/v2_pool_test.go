package maverick

import (
	"math"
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

func TestMaverickV2(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Arbitrum)

	// MaverickV2
	ctx.MustRegisterFactory(NewMaverickV2ProtocolFactory(
		ctx,
		name.MaverickV2Arb,
		common.HexToAddress("0x0A7e848Aca42d879EF06507Fca0E7b33A0a63c1e"),
		common.HexToAddress("0x942646b0A8B42Af1e1044439013436a9a3e080b5"),
	))

	gho := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0x7dfF72693f6A4149b17e7C6314655f6A9F7c8B33"), 18)
	usdc := token.NewPartialToken(chain.Arbitrum, common.HexToAddress("0xaf88d065e77c8cC2239327C5EDb3A432268e5831"), 6)

	from := usdc
	to := gho

	ctx.FindProtocols(from, to, nil, nil)
	time.Sleep(5 * time.Second)

	amount, _ := new(big.Int).SetString("99959670836", 10)
	address := common.HexToAddress("0x19D613EDFA9DB4a009582103F585369e3f89fd34")

	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: address.Hex(),
		From:       from,
		To:         to,
		Input:      amount,

		Subscribe: []common.Address{
			// address,
		},
	}

	quoterAbi, _ := abi.JSON(strings.NewReader(`[{
        "inputs": [
            {
                "internalType": "contract IMaverickV2Pool",
                "name": "pool",
                "type": "address"
            },
            {
                "internalType": "uint128",
                "name": "amount",
                "type": "uint128"
            },
            {
                "internalType": "bool",
                "name": "tokenAIn",
                "type": "bool"
            },
            {
                "internalType": "bool",
                "name": "exactOutput",
                "type": "bool"
            },
            {
                "internalType": "int32",
                "name": "tickLimit",
                "type": "int32"
            }
        ],
        "name": "calculateSwap",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "amountIn",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "amountOut",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "gasEstimate",
                "type": "uint256"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    }]`))

	quoter := common.HexToAddress("0xb40AfdB85a07f37aE217E7D6462e609900dD8D7A")
	tickLimit := math.MaxInt32
	if to.SortsBefore(from) {
		tickLimit = math.MinInt32
	}
	calldata, _ := quoterAbi.Pack("calculateSwap", address, amount, from.SortsBefore(to), false, int32(tickLimit))
	msg := ethereum.CallMsg{To: &quoter, Data: calldata}
	po.CallMsg = msg

	po.Unpacker = func(res []byte) (any, error) {
		u, err := quoterAbi.Unpack("calculateSwap", res)
		return u[1], err
	}

	err := po.Verify(t, 234711997, 234715881-234713802, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
