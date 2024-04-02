package nerve

import (
	"math/big"
	"testing"
	"time"

	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/testsuite"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func TestNerveAddLiquidity(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Polygon)

	dai := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063"), 18)
	usdc := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6)
	usdt := token.NewPartialToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6)

	ctx.MustRegisterFactory(NewNerveProtocolFactory(
		ctx,
		name.SynapsePolygon,
		common.HexToAddress("0xBa1001B33bB8294880bE56323d9D8634827Bcb0f"), // SwapDeployer
		SynapseAbi,
	).Add(
		common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5"),
		common.HexToAddress("0x7479e1Bc2F2473f9e78c89B4210eb6d55d33b645"),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB6c473756050dE474286bED418B77Aeac39B02aF"), 18), // nUSD
		dai, usdc, usdt,
	))

	amount, _ := new(big.Int).SetString("1000000000", 10)
	pool := common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5")

	from := usdt
	to := usdc
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	abi := SynapseAbi
	calldata, _ := abi.Pack("calculateSwap", uint8(3), uint8(2), amount)
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("calculateSwap", res)
		return u[0], err
	}

	err := po.Verify(t, 55327963, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNerveRemoveLiquidityOne(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Polygon)

	dai := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063"), 18)
	usdc := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6)
	usdt := token.NewPartialToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6)

	ctx.MustRegisterFactory(NewNerveProtocolFactory(
		ctx,
		name.SynapsePolygon,
		common.HexToAddress("0xBa1001B33bB8294880bE56323d9D8634827Bcb0f"), // SwapDeployer
		SynapseAbi,
	).Add(
		common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5"),
		common.HexToAddress("0x7479e1Bc2F2473f9e78c89B4210eb6d55d33b645"),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB6c473756050dE474286bED418B77Aeac39B02aF"), 18), // nUSD
		dai, usdc, usdt,
	))

	amount, _ := new(big.Int).SetString("1000000000", 10)
	pool := common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5")

	from := usdt
	to := usdc
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	abi := SynapseAbi
	calldata, _ := abi.Pack("calculateSwap", uint8(3), uint8(2), amount)
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("calculateSwap", res)
		return u[0], err
	}

	err := po.Verify(t, 55304529, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNerveRemoveLiquidity(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Polygon)

	dai := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063"), 18)
	usdc := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6)
	usdt := token.NewPartialToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6)

	ctx.MustRegisterFactory(NewNerveProtocolFactory(
		ctx,
		name.SynapsePolygon,
		common.HexToAddress("0xBa1001B33bB8294880bE56323d9D8634827Bcb0f"), // SwapDeployer
		SynapseAbi,
	).Add(
		common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5"),
		common.HexToAddress("0x7479e1Bc2F2473f9e78c89B4210eb6d55d33b645"),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB6c473756050dE474286bED418B77Aeac39B02aF"), 18), // nUSD
		dai, usdc, usdt,
	))

	amount, _ := new(big.Int).SetString("1000000000", 10)
	pool := common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5")

	from := usdt
	to := usdc
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	abi := SynapseAbi
	calldata, _ := abi.Pack("calculateSwap", uint8(3), uint8(2), amount)
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("calculateSwap", res)
		return u[0], err
	}

	err := po.Verify(t, 55095130, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNerveSwap(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Polygon)

	dai := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063"), 18)
	usdc := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6)
	usdt := token.NewPartialToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6)

	ctx.MustRegisterFactory(NewNerveProtocolFactory(
		ctx,
		name.SynapsePolygon,
		common.HexToAddress("0xBa1001B33bB8294880bE56323d9D8634827Bcb0f"), // SwapDeployer
		SynapseAbi,
	).Add(
		common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5"),
		common.HexToAddress("0x7479e1Bc2F2473f9e78c89B4210eb6d55d33b645"),
		token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xB6c473756050dE474286bED418B77Aeac39B02aF"), 18), // nUSD
		dai, usdc, usdt,
	))

	amount, _ := new(big.Int).SetString("1000000000", 10)
	pool := common.HexToAddress("0x85fCD7Dd0a1e1A9FCD5FD886ED522dE8221C3EE5")

	from := usdt
	to := usdc
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	abi := SynapseAbi
	calldata, _ := abi.Pack("calculateSwap", uint8(3), uint8(2), amount)
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("calculateSwap", res)
		return u[0], err
	}

	err := po.Verify(t, 55354481, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
