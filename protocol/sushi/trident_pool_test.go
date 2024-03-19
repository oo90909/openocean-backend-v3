package sushi

import (
	"math/big"
	"testing"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/sushi"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/testsuite"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

func TestTridentStablePool(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Polygon)

	ctx.MustRegisterFactory(NewTridentProtocolFactory(
		ctx,
		name.SushiStablePolygon,
		common.HexToAddress("0x2A0Caa28331bC6a18FF195f06694f90671dE70f2"),
		common.HexToAddress("0x2f28678432edF5243955054cC04a32B18ca63c97"),
		common.HexToAddress("0x0319000133d3AdA02600f0875d2cf03D442C3367"),
		true,
	))

	wmatic := token.EtherOnChain(chain.Polygon).Wrapped()
	usdc := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6)
	amount, _ := new(big.Int).SetString("10000000000000000000", 10)
	pool := common.HexToAddress("0xb3Bae18d97b6473539e0E918f2D7eB4E5035D197")

	from := wmatic
	to := usdc
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	args := abi.Arguments{
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.Uint256Type},
	}
	abi := abis.Get(sushi.TridentPoolABI)
	data, _ := args.Pack(from.Address(), amount)
	calldata, _ := abi.Pack("getAmountOut", data)
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("getAmountOut", res)
		return u[0], err
	}

	err := po.Verify(t, 54799052, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}

func TestTridentConstantPool(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Polygon)

	ctx.MustRegisterFactory(NewTridentProtocolFactory(
		ctx,
		name.SushiTridentPolygon,
		common.HexToAddress("0x05689fCfeE31FCe4a67FbC7Cab13E74F80A4E288"),
		common.HexToAddress("0x351447fc9bd20A917783E159e61E86EDDA0b0187"),
		common.HexToAddress("0x0319000133d3AdA02600f0875d2cf03D442C3367"),
		false,
	))
	ctx.MustRegisterFactory(NewTridentProtocolFactory(
		ctx,
		name.SushiTridentPolygon,
		common.HexToAddress("0x28890e3C0aA9B4b48b1a716f46C9abc9B12abfab"),
		common.HexToAddress("0x2f28678432edF5243955054cC04a32B18ca63c97"),
		common.HexToAddress("0x0319000133d3AdA02600f0875d2cf03D442C3367"),
		false,
	))

	wmatic := token.EtherOnChain(chain.Polygon).Wrapped()
	// usdc := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6)
	weth := token.NewPartialToken(chain.Polygon, common.HexToAddress("0x7ceB23fD6bC0adD59E62ac25578270cFf1b9f619"), 18)
	amount, _ := new(big.Int).SetString("10000000000000000000", 10)
	pool := common.HexToAddress("0xCcAb6b8ca444378541177fA30e32Df6A187839dE")

	from := wmatic
	to := weth
	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,

		Subscribe: []common.Address{},
	}

	args := abi.Arguments{
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.Uint256Type},
	}
	abi := abis.Get(sushi.TridentPoolABI)
	data, _ := args.Pack(from.Address(), amount)
	calldata, _ := abi.Pack("getAmountOut", data)
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("getAmountOut", res)
		return u[0], err
	}

	err := po.Verify(t, 54799217, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
