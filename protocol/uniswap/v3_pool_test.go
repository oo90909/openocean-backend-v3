package uniswap

import (
	"math/big"
	"testing"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/testsuite"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func TestUniswapV3(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Base)

	// UniswapV3
	ctx.MustRegisterFactory(
		NewUniswapV3ProtocolFactory(
			ctx,
			name.UniswapV3Base,
			common.HexToAddress("0x33128a8fC17869897dcE68Ed026d694621f6FDfD"),
			DefaultV3Fees,
			UniswapV3FactoryAbi,
			V3Config{
				Variant:        variant.UniswapV3,
				StateMulticall: common.HexToAddress("0x7160f736c52e1e78e92FD4eE4D73e21A7Cf4F950"),
			},
		),
	)

	weth := token.EtherOnChain(chain.Base).Wrapped()
	usdc := token.NewPartialToken(chain.Base, common.HexToAddress("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"), 6)
	amount, _ := new(big.Int).SetString("2000000000000000", 10)
	address := common.HexToAddress("0xd0b53D9277642d899DF5C87A3966A349A798F224")

	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: address.Hex(),
		From:       weth,
		To:         usdc,
		Input:      amount,

		Subscribe: []common.Address{
			// address,
			// common.HexToAddress("0x102c776DDB30C754dEd4fDcC77A19230A60D4e4f"),
		},
	}

	a := abis.Get(uniswap.UniswapV3QuoterV2ABI)

	param := uniswap.IQuoterV2QuoteExactInputSingleParams{
		TokenIn:           weth.Address(),
		TokenOut:          usdc.Address(),
		AmountIn:          amount,
		Fee:               big.NewInt(500),
		SqrtPriceLimitX96: constants.BigZero,
	}
	quoter := common.HexToAddress("0x3d4e44Eb1374240CE5F1B871ab261CD16335B76a")

	calldata, _ := a.Pack("quoteExactInputSingle", param)
	msg := ethereum.CallMsg{To: &quoter, Data: calldata}
	po.CallMsg = msg

	po.Unpacker = func(res []byte) (any, error) {
		u, err := a.Unpack("quoteExactInputSingle", res)
		return u[0], err
	}

	err := po.Verify(t, 16047539, 2, 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
