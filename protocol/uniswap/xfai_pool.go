package uniswap

import (
	"math/big"

	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/core/types"
)

type xFaiState struct {
	Reserve *big.Int `json:"rsv"`
	Weight  *big.Int `json:"wght"`
	Fee     *big.Int `json:"fee"`
}

type xFaiProtocol struct {
	protocol.BaseStatefulProtocol[xFaiState]

	base  token.Token
	quote token.Token
}

func (p *xFaiProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *xFaiProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve.Cmp(constants.BigZero) <= 0 || state.Weight.Cmp(constants.BigZero) <= 0 {
		return nil
	}

	inReserve, outReserve := state.Reserve, state.Weight
	if from.Equals(p.base) {
		inReserve, outReserve = outReserve, inReserve
	}
	fn := state.Fee
	fd := big.NewInt(10000)
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(constants.MaxUint112) > 0 {
			return constants.BigZero, gas, nil
		}
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))              // input * (fd - fn)
		numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
		denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
		output := new(big.Int).Div(numerator, denominator)
		return output, gas, nil
	}
}

func (p *xFaiProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	_, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}
	receiver := p.Receiver(b, args)

	data, _ := xFaiCoreAbi.Pack("swap", from.Address(), to.Address(), receiver)
	call := b.BuildCallWithTarget(data, p.Factory().(*XFaiProtocolFactory).core)

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *xFaiProtocol) Identifier() string {
	return p.Factory().(*XFaiProtocolFactory).identifier(p.quote)
}

func (p *xFaiProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	return &xFaiState{
		Reserve: reserves[0].(*big.Int),
		Weight:  reserves[1].(*big.Int),
		Fee:     raws[1].(*big.Int),
	}
}

func (p *xFaiProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	core := multicall.NewContract(p.Factory().(*XFaiProtocolFactory).core, xFaiCoreAbi)
	return []*multicall.ContractCall{
		mc.Call("getStates"),
		core.Call("getTotalFee"),
	}
}

func (p *xFaiProtocol) processLog(s *xFaiState, log *types.Log, header *types.Header) (*xFaiState, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.XFaiPoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		return &xFaiState{
			Reserve: sync.Reserve,
			Weight:  sync.Weight,
			Fee:     s.Fee,
		}, nil
	}
	return nil, nil
}
