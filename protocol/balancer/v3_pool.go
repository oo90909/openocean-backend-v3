package balancer

import (
	"math/big"
	goslices "slices"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type baseBalanceV3Protocol struct {
	vault    common.Address
	router   common.Address
	poolType PoolType
	tokens   []token.Token
	backends []protocol.Protocol
}

func (p *baseBalanceV3Protocol) Supports(t token.Token) bool {
	if goslices.ContainsFunc(p.tokens, func(v token.Token) bool {
		return v.Equals(t)
	}) {
		return true
	}
	return slices.Some(p.backends, func(i int, p protocol.Protocol) bool {
		return p.Supports(t)
	})
}

func (p *baseBalanceV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	swap, _ := v3RouterAbi.Pack(
		"swapSingleTokenExactIn",
		common.HexToAddress(args.ProtocolId),
		from.Address(),
		to.Address(),
		amount,
		constants.BigZero,
		constants.Deadline,
		false,
		[]byte{},
	)
	call := b.BuildCallWithTarget(swap, p.router)
	bias := big.NewInt(4 + 32*3)

	approve, approveBias := b.Permit2ApproveCalls(from, p.router, amount)
	if b.FirstInRoute {
		b.Append(approve[0], approve[1], call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve[0], approve[1], call}, []*big.Int{approveBias[0], approveBias[1], bias})
	}
}
