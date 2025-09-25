package psm

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/psm"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
)

var DECIMAL_PRECISIONS = constants.U256Pows[18]

type YalaPsmProtocolFactory struct {
	protocol.BaseFactory

	debet token.Token
	peg   token.Token
	p     *yalaPsmProtocol
}

func NewYalaPsmProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, debet, peg token.Token) protocol.Factory {
	f := &YalaPsmProtocolFactory{debet: debet, peg: peg}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Wrapping = true

	p := &yalaPsmProtocol{debet: debet, peg: peg}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, nil)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(psm.YalaPsmABI)
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	f.p = p
	return f
}

func (f *YalaPsmProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.debet.Equals(from) && f.peg.Equals(to)) || (f.debet.Equals(to) && f.peg.Equals(from)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

type yalaPsmState struct {
	FeeIn           *big.Int `json:"fi"`
	FeeOut          *big.Int `json:"fo"`
	PriceFactor     *big.Int `json:"pf"`
	SupplyCap       *big.Int `json:"sc"`
	TotalActivedebt *big.Int `json:"tad"`
	PegTokenBalance *big.Int `json:"ptb"`
}

type yalaPsmProtocol struct {
	protocol.BaseStatefulProtocol[yalaPsmState]

	debet token.Token
	peg   token.Token
}

func (p *yalaPsmProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &yalaPsmState{
		FeeIn:           raws[0].(*big.Int),
		FeeOut:          raws[1].(*big.Int),
		PriceFactor:     raws[2].(*big.Int),
		SupplyCap:       raws[3].(*big.Int),
		TotalActivedebt: raws[4].(*big.Int),
		PegTokenBalance: raws[5].(*big.Int),
	}
}

func (p *yalaPsmProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	ec := multicall.NewContract(p.peg.Address(), abis.Erc20Abi)
	return []*multicall.ContractCall{
		mc.Call("feeIn"),
		mc.Call("feeOut"),
		mc.Call("priceFactor"),
		mc.Call("supplyCap"),
		mc.Call("totalActivedebt"),
		ec.Call("balanceOf", p.Address()),
	}
}

func (p *yalaPsmProtocol) Supports(t token.Token) bool {
	return p.debet.Equals(t) || p.peg.Equals(t)
}

func (p *yalaPsmProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(88_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := constants.BigZero
		if p.debet.Equals(from) {
			output = state.estimateSell(input)
		} else if p.debet.Equals(to) {
			output = state.estimateBuy(input)
		}
		return output, gas, nil
	}
}

func (p *yalaPsmProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if p.debet.Equals(from) {
		data, _ = p.Abi.Pack("sell", amount)
	} else {
		data, _ = p.Abi.Pack("buy", amount)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (s *yalaPsmState) estimateBuy(amount *big.Int) *big.Int {
	amountPegToken := uint256.MustFromBig(amount)
	feeIn := uint256.MustFromBig(s.FeeIn)
	priceFactor := uint256.MustFromBig(s.PriceFactor)
	supplyCap := uint256.MustFromBig(s.SupplyCap)
	totalActivedebt := uint256.MustFromBig(s.TotalActivedebt)
	fee := constants.U256Zero
	if feeIn.Gt(constants.U256Zero) {
		fee = new(uint256.Int).Mul(amountPegToken, feeIn)
		fee = new(uint256.Int).Mul(fee, priceFactor)
		fee = new(uint256.Int).Div(fee, DECIMAL_PRECISIONS)
	}
	amountDebtTokenReceived := new(uint256.Int).Mul(amountPegToken, priceFactor)
	amountDebtTokenReceived = new(uint256.Int).Sub(amountDebtTokenReceived, fee)

	if new(uint256.Int).Add(totalActivedebt, amountDebtTokenReceived).Gt(supplyCap) {
		return constants.BigZero
	}
	if feeIn.Gt(constants.U256Zero) && !fee.Gt(constants.U256Zero) {
		return constants.BigZero
	}
	return amountDebtTokenReceived.ToBig()
}

func (s *yalaPsmState) estimateSell(amount *big.Int) *big.Int {
	amountDebtToken := uint256.MustFromBig(amount)
	feeOut := uint256.MustFromBig(s.FeeOut)
	priceFactor := uint256.MustFromBig(s.PriceFactor)
	pegTokenBalance := uint256.MustFromBig(s.PegTokenBalance)
	fee := constants.U256Zero
	if feeOut.Gt(constants.U256Zero) {
		fee = new(uint256.Int).Mul(amountDebtToken, feeOut)
		fee = new(uint256.Int).Div(fee, DECIMAL_PRECISIONS)
	}
	amountPegTokenReceived := new(uint256.Int).Sub(amountDebtToken, fee)
	amountPegTokenReceived = new(uint256.Int).Div(amountPegTokenReceived, priceFactor)

	if feeOut.Gt(constants.U256Zero) && !fee.Gt(constants.U256Zero) {
		return constants.BigZero
	}
	if amountPegTokenReceived.Gt(pegTokenBalance) {
		return constants.BigZero
	}
	return amountPegTokenReceived.ToBig()
}
