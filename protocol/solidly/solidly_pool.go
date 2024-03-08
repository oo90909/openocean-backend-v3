package solidly

import (
	"math/big"

	"backend.v3/abis/generated/solidly"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/core/types"
)

type solidlyState struct {
	Reserve0       *big.Int   `json:"rsv0"`
	Reserve1       *big.Int   `json:"rsv1"`
	FeeNumerators  []*big.Int `json:"feeN,omitempty"`
	FeeDenominator *big.Int   `json:"feeD,omitempty"`
	Stable         bool       `json:"stable"` // some pool has dynamic stable flag, e.g. Camelot
}

func (s *solidlyState) encodedFee(zeroForOne bool) *big.Int {
	fn := s.FeeNumerators[0]
	if len(s.FeeNumerators) > 1 && !zeroForOne {
		fn = s.FeeNumerators[1]
	}
	fee := new(big.Int).Set(s.FeeDenominator)
	return fee.Lsh(fee, 12).Add(fee, fn)
}

type solidlyLikeProtocol struct {
	protocol.BaseStatefulProtocol[solidlyState]

	token0         token.Token
	token1         token.Token
	fee            *Fee
	stable         bool
	camelotVariant bool
}

func (p *solidlyLikeProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	state := &solidlyState{Reserve0: reserves[0].(*big.Int), Reserve1: reserves[1].(*big.Int)}
	state.Stable = p.stable

	if p.camelotVariant {
		state.Stable = raws[1].(bool)
		state.FeeNumerators = []*big.Int{
			new(big.Int).SetUint64(uint64(reserves[2].(uint16))),
			new(big.Int).SetUint64(uint64(reserves[3].(uint16))),
		}
		state.FeeDenominator = DefaultCamelotFeeDenominator
	} else if len(raws) > 1 {
		state.FeeNumerators, state.FeeDenominator = p.fee.Normalizer(raws[1:], p.stable)
	} else if p.fee.Normalizer != nil {
		state.FeeNumerators, state.FeeDenominator = p.fee.Normalizer(nil, p.stable)
	} else {
		// default fee 1/10000
		state.FeeNumerators = []*big.Int{DefaultFeeNumerator}
		state.FeeDenominator = DefaultFeeDenominator
	}
	return state
}

func (p *solidlyLikeProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{mc.Call("getReserves")}
	if p.camelotVariant {
		// the fees of camelot variant protocols are fetched by `getReserves`
		calls = append(calls, mc.Call("stableSwap"))
	} else if p.fee.FeeCalls != nil {
		calls = append(calls, p.fee.FeeCalls(p.Address(), p.stable)...)
	}
	return calls
}

func (p *solidlyLikeProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *solidlyLikeProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input, p.camelotVariant), gas, nil
	}
}

func (p *solidlyLikeProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}
	state := p.StaleState()
	call := b.SolidlyCall(p.Address(), from, to, receiver, state.encodedFee(from.SortsBefore(to)), p.camelotVariant)

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *solidlyLikeProtocol) Identifier() string {
	return p.Factory().(*SolidlyLikeProtocolFactory).identifier(p.token0, p.token1, p.stable)
}

func (p *solidlyLikeProtocol) processLog(s *solidlyState, log *types.Log, header *types.Header) (*solidlyState, error) {
	switch log.Topics[0] {
	case SolidlyPoolAbi.Events["Sync"].ID:
		sync := new(solidly.SolidlyPoolSync)
		if err := state.Unpack(sync, "Sync", SolidlyPoolAbi, log); err != nil {
			return nil, err
		}
		return &solidlyState{
			Reserve0:       sync.Reserve0,
			Reserve1:       sync.Reserve1,
			FeeNumerators:  s.FeeNumerators,
			FeeDenominator: s.FeeDenominator,
			Stable:         s.Stable,
		}, nil
	case CamelotPoolAbi.Events["Sync"].ID:
		sync := new(solidly.CamelotPoolSync)
		if err := state.Unpack(sync, "Sync", CamelotPoolAbi, log); err != nil {
			return nil, err
		}
		return &solidlyState{
			Reserve0:       sync.Reserve0,
			Reserve1:       sync.Reserve1,
			FeeNumerators:  s.FeeNumerators,
			FeeDenominator: s.FeeDenominator,
			Stable:         s.Stable,
		}, nil
	case FeePoolAbi.Events["SetFee"].ID:
		event := new(solidly.FeePoolSetFee)
		if err := state.Unpack(event, "SetFee", FeePoolAbi, log); err != nil {
			return nil, err
		}
		c := &solidlyState{
			Reserve0:       s.Reserve0,
			Reserve1:       s.Reserve1,
			FeeNumerators:  []*big.Int{event.NewFee},
			FeeDenominator: s.FeeDenominator,
			Stable:         s.Stable,
		}
		return c, nil
	default:
		return nil, nil
	}
}
