package balancer

import (
	"math/big"
	"testing"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/testsuite"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func TestBalancerV2(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Base)

	// BalancerV2
	ctx.MustRegisterFactory(NewBalancerV2ProtocolFactory(
		ctx,
		name.BalancerV2Base,
		common.HexToAddress("0xBA12222222228d8Ba445958a75a0704d566BF2C8"),
		"https://api.studio.thegraph.com/query/24660/balancer-base-v2/version/latest",
		nil,
	))

	eeth := token.NewPartialToken(ctx.ChainId(), common.HexToAddress("0x04C0599Ae5A44757c0af6F9eC3b93da8976c150A"), 18)
	weth := token.EtherOnChain(ctx.ChainId()).Wrapped()

	from := weth
	to := eeth

	ctx.FindProtocols(from, to, nil, nil)
	time.Sleep(5 * time.Second)
	ctx.FindProtocols(from, to, nil, nil)
	time.Sleep(5 * time.Second)

	amount, _ := new(big.Int).SetString("262681000000000000", 10)
	address := common.HexToAddress("0xaB99a3e856dEb448eD99713dfce62F937E2d4D74")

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

	a := abis.Get(balancer.BalancerV2ComposableStablePoolABI)

	calldata, _ := a.Pack("getRate")
	msg := ethereum.CallMsg{To: &address, Data: calldata}
	po.CallMsg = msg

	po.Unpacker = func(res []byte) (any, error) {
		u, err := a.Unpack("getRate", res)
		return u[0], err
	}

	err := po.Verify(t, 15443170, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
