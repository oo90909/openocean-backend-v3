package mantis

import (
	"math/big"
	"testing"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/mantis"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/testsuite"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

var polygonTokens = map[string]token.Token{
	"dai":  token.NewPartialToken(chain.Polygon, common.HexToAddress("0x8f3Cf7ad23Cd3CaDbD9735AFf958023239c6A063"), 18),
	"usdc": token.NewPartialToken(chain.Polygon, common.HexToAddress("0x2791bca1f2de4661ed88a30c99a7a9449aa84174"), 6),
	"usdt": token.NewPartialToken(chain.Polygon, common.HexToAddress("0xc2132D05D31c914a87C6611C10748AEb04B58e8F"), 6),
}

func TestManitsPool(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Polygon)

	ctx.MustRegisterFactory(NewMantisProtocolFactory(
		ctx,
		name.MantisSwap,
		common.HexToAddress("0x62Ba5e1AB1fa304687f132f67E35bFC5247166aD"),
		[]MantisToken{
			{Asset: polygonTokens["dai"], LpToken: token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4b3BFcaa4F8BD4A276B81C110640dA634723e64B"), 18), Feed: common.HexToAddress("0x4746DeC9e833A82EC7C2C1356372CcF2cfcD2F3D"), Aggregator: common.HexToAddress("0x62439095489Eb5dE4572de632248682c09a05Ad4")},
			{Asset: polygonTokens["usdc"], LpToken: token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe03aec0d08B3158350a9aB99f6Cea7bA9513B889"), 6), Feed: common.HexToAddress("0xfE4A8cc5b5B2366C1B58Bea3858e81843581b2F7"), Aggregator: common.HexToAddress("0xf9c53A834F60cBbE40E27702276fBc0819B3aFAD")},
			{Asset: polygonTokens["usdt"], LpToken: token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe8A1eAD2F4c454e319b76fA3325B754C47Ce1820"), 6), Feed: common.HexToAddress("0x0A6513e40db6EB1b165753AD52E80663aeA50545"), Aggregator: common.HexToAddress("0x3011E9D73E9b01A593dA032F41626E6bbE9e408D")},
		},
	))

	usdtLP := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0xe8A1eAD2F4c454e319b76fA3325B754C47Ce1820"), 6)
	daiLP := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x4b3BFcaa4F8BD4A276B81C110640dA634723e64B"), 18)

	amount, _ := new(big.Int).SetString("3000000", 10)
	pool := common.HexToAddress("0x62Ba5e1AB1fa304687f132f67E35bFC5247166aD")

	from := polygonTokens["usdt"]
	to := polygonTokens["dai"]
	po := &testsuite.ProtocolOutput{
		Ctx:        ctx,
		ProtocolId: pool.Hex(),
		From:       from,
		To:         to,
		Input:      amount,
	}

	abi := abis.Get(mantis.MantisPoolABI)
	calldata, _ := abi.Pack("getSwapAmount", usdtLP.Address(), daiLP.Address(), amount, false, big.NewInt(0), big.NewInt(0))
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("getSwapAmount", res)
		return new(big.Int).Sub(new(big.Int).Sub(u[0].(*big.Int), u[1].(*big.Int)), u[3].(*big.Int)), err
	}

	err := po.Verify(t, 55355580, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
