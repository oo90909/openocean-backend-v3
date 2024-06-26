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

	ctx.MustRegisterFactory(
		NewMantisProtocolFactory(
			ctx,
			name.MantisSwap,
			common.HexToAddress("0x62Ba5e1AB1fa304687f132f67E35bFC5247166aD"),
			polygonTokens["dai"], polygonTokens["usdc"], polygonTokens["usdt"],
		),
	)

	time.Sleep(5 * time.Second)

	usdtLP := common.HexToAddress("0xe8A1eAD2F4c454e319b76fA3325B754C47Ce1820")
	daiLP := common.HexToAddress("0x4b3BFcaa4F8BD4A276B81C110640dA634723e64B")

	amount, _ := new(big.Int).SetString("600000000", 10)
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
	calldata, _ := abi.Pack("getSwapAmount", usdtLP, daiLP, amount, false, big.NewInt(0), big.NewInt(0))
	po.CallMsg = ethereum.CallMsg{To: &pool, Data: calldata}
	po.Unpacker = func(res []byte) (any, error) {
		u, err := abi.Unpack("getSwapAmount", res)
		return u[0], err
	}

	err := po.Verify(t, 55546049, 10, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
