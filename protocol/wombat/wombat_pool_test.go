package wombat

import (
	"math/big"
	"testing"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/wombat"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/testsuite"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func TestWombat(t *testing.T) {
	ctx := protocol.ContextOfChain(chain.Eth)

	eure := token.NewPartialToken(chain.Eth, common.HexToAddress("0x3231Cb76718CDeF2155FC47b5286d82e6eDA273f"), 18)
	ageur := token.NewPartialToken(chain.Eth, common.HexToAddress("0x1a7e4e63778B4f12a199C062f3eFdD288afCBce8"), 18)

	// Wombat
	ctx.MustRegisterFactory(
		NewWombatProtocolFactory(
			ctx,
			name.Wombat,
			common.HexToAddress("0x5781b4fe4fAdB61ea2483eEDD9498388F9b353b1"),
			common.HexToAddress("0xE506D93B4f37d6b6efCe050bc610b116693DeE6d"),
		).Add(
			common.HexToAddress("0x0020A8890e723CD94660A5404C4BCCBB91680db6"), ageur, eure,
		),
	)

	amount, _ := new(big.Int).SetString("1000000000000000000", 10)
	address := common.HexToAddress("0x0020A8890e723CD94660A5404C4BCCBB91680db6")

	from := ageur
	to := eure

	po := &testsuite.ProtocolOutput{
		Ctx: ctx,

		ProtocolId: address.Hex(),
		From:       from,
		To:         to,
		Input:      amount,

		Subscribe: []common.Address{},
	}

	a := abis.Get(wombat.WombatPoolABI)

	calldata, _ := a.Pack("quotePotentialSwap", from.Address(), to.Address(), amount)
	msg := ethereum.CallMsg{To: &address, Data: calldata}
	po.CallMsg = msg

	po.Unpacker = func(res []byte) (any, error) {
		u, err := a.Unpack("quotePotentialSwap", res)
		return u[0], err
	}

	err := po.Verify(t, 19735424, 2, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
}
