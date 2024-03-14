package traderjoe

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/traderjoe"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type traderJoeProtocol struct {
	protocol.BaseStatefulProtocol[traderJoeState]

	token0  token.Token
	token1  token.Token
	binStep uint64
}

func (p *traderJoeProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &traderJoeState{BinStep: p.binStep}
	if p.Abi == v2PairAbi {
		state.ActiveId = raws[0].([]any)[2].(*big.Int)
		state.Reversed = raws[1].(common.Address) == p.token1.Address()
		var fee traderjoe.FeeHelperFeeParameters
		abi.ConvertType(raws[2], &fee)
		state.Fee = &traderJoeFee{
			BaseFactor:               fee.BaseFactor,
			FilterPeriod:             fee.FilterPeriod,
			DecayPeriod:              fee.DecayPeriod,
			ReductionFactor:          fee.ReductionFactor,
			VariableFeeControl:       fee.VariableFeeControl,
			ProtocolShare:            fee.ProtocolShare,
			MaxVolatilityAccumulator: fee.MaxVolatilityAccumulated,
			VolatilityAccumulator:    fee.VolatilityAccumulated,
			VolatilityReference:      fee.VolatilityReference,
			IdReference:              fee.IndexRef,
			TimeOfLastUpdate:         fee.Time,
		}
		var bins []traderJoeBin
		abi.ConvertType(raws[3], &bins)
		state.Bins = bins
	} else {
		state.ActiveId = raws[0].(*big.Int)
		state.Reversed = raws[1].(common.Address) == p.token1.Address()
		static := raws[2].([]any)
		variable := raws[3].([]any)
		state.Fee = &traderJoeFee{
			BaseFactor:               static[0].(uint16),
			FilterPeriod:             static[1].(uint16),
			DecayPeriod:              static[2].(uint16),
			ReductionFactor:          static[3].(uint16),
			VariableFeeControl:       static[4].(*big.Int),
			ProtocolShare:            static[5].(uint16),
			MaxVolatilityAccumulator: static[6].(*big.Int),
			VolatilityAccumulator:    variable[0].(*big.Int),
			VolatilityReference:      variable[1].(*big.Int),
			IdReference:              variable[2].(*big.Int),
			TimeOfLastUpdate:         variable[3].(*big.Int),
		}
		var bins []traderJoeBin
		abi.ConvertType(raws[4], &bins)
		state.Bins = bins
	}
	return state
}

func (p *traderJoeProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	lens := multicall.NewContract(p.Factory().(*TraderJoeProtocolFactory).binLens, abis.Get(traderjoe.TraderJoeBinLensABI))
	if p.Abi == v2PairAbi {
		return []*multicall.ContractCall{
			mc.Call("getReservesAndId"),
			mc.Call("tokenX"),
			mc.Call("feeParameters"),
			lens.Call("getBinsInRangeBidirection", p.Address(), uint32(1024)),
		}
	}
	return []*multicall.ContractCall{
		mc.Call("getActiveId"),
		mc.Call("getTokenX"),
		mc.Call("getStaticFeeParameters"),
		mc.Call("getVariableFeeParameters"),
		lens.Call("getBinsInRangeBidirection", p.Address(), uint32(1024)),
	}
}

func (p *traderJoeProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *traderJoeProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO gas price
	swapForY := from.SortsBefore(to) != state.Reversed

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(swapForY, input), gas, nil
	}
}

func (p *traderJoeProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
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

	state := p.StaleState() // should never be nil if the BuildCalls() is called
	swapForY := from.SortsBefore(to) != state.Reversed
	data, _ := p.Abi.Pack("swap", swapForY, receiver)
	call := b.BuildCallWithTarget(data, p.Address())

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *traderJoeProtocol) processBlockLogs(s *traderJoeState, logs []*types.Log, header *types.Header) (*traderJoeState, error) {
	// group swap events
	ids := make([]*big.Int, 0)
	amountsIn := make([]*big.Int, 0)
	amountsOut := make([]*big.Int, 0)
	var activeId, volatilityAccumulator *big.Int
	var err error

	for _, log := range logs {
		if log.Topics[0] == v21PairAbi.Events["Swap"].ID {
			event := new(traderjoe.TraderJoeV21PairSwap)
			if err = state.Unpack(event, "Swap", v21PairAbi, log); err != nil {
				return nil, err
			}
			ids = append(ids, event.Id)
			amountsIn = append(amountsIn, new(big.Int).SetBytes(event.AmountsIn[:]))
			amountsOut = append(amountsOut, new(big.Int).SetBytes(event.AmountsOut[:]))
			activeId = event.Id
			volatilityAccumulator = event.VolatilityAccumulator
		} else if log.Topics[0] == v2PairAbi.Events["Swap"].ID {
			event := new(traderjoe.TraderJoeV2PairSwap)
			if err = state.Unpack(event, "Swap", v2PairAbi, log); err != nil {
				return nil, err
			}
			ids = append(ids, event.Id)
			if event.SwapForY {
				amountsIn = append(amountsIn, event.AmountIn)
				amountsOut = append(amountsOut, new(big.Int).Lsh(event.AmountOut, 128))
			} else {
				amountsIn = append(amountsIn, new(big.Int).Lsh(event.AmountIn, 128))
				amountsOut = append(amountsOut, event.AmountOut)
			}
			activeId = event.Id
			volatilityAccumulator = event.VolatilityAccumulated
		} else {
			if len(ids) > 0 {
				if s, err = s.onSwaps(ids, amountsIn, amountsOut, activeId, volatilityAccumulator, header); err != nil {
					return nil, err
				}
				ids = make([]*big.Int, 0)
				amountsIn = make([]*big.Int, 0)
				amountsOut = make([]*big.Int, 0)
			}
			if s, err = p.processLog(s, log, header); err != nil {
				return nil, err
			}
		}
	}
	if len(ids) > 0 {
		return s.onSwaps(ids, amountsIn, amountsOut, activeId, volatilityAccumulator, header)
	}
	return s, nil
}

func (p *traderJoeProtocol) processLog(s *traderJoeState, log *types.Log, header *types.Header) (*traderJoeState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["DepositedToBins"].ID:
		event := new(traderjoe.TraderJoeV21PairDepositedToBins)
		if err := state.Unpack(event, "DepositedToBins", p.Abi, log); err != nil {
			return nil, err
		}
		amounts := make([]*big.Int, len(event.Amounts))
		for i, amount := range event.Amounts {
			amounts[i] = new(big.Int).SetBytes(amount[:])
		}
		return s.onDepositedToBins(event.Ids, amounts, header)

	case p.Abi.Events["DepositedToBin"].ID:
		event := new(traderjoe.TraderJoeV2PairDepositedToBin)
		if err := state.Unpack(event, "DepositedToBin", p.Abi, log); err != nil {
			return nil, err
		}
		amount := new(big.Int).Lsh(event.AmountY, 128)
		amount = amount.Add(amount, event.AmountX)
		return s.onDepositedToBins([]*big.Int{event.Id}, []*big.Int{amount}, header)

	case p.Abi.Events["WithdrawnFromBins"].ID:
		event := new(traderjoe.TraderJoeV21PairWithdrawnFromBins)
		if err := state.Unpack(event, "WithdrawnFromBins", p.Abi, log); err != nil {
			return nil, err
		}
		amounts := make([]*big.Int, len(event.Amounts))
		for i, amount := range event.Amounts {
			amounts[i] = new(big.Int).SetBytes(amount[:])
		}
		return s.onWithdrawnFromBins(event.Ids, amounts)

	case p.Abi.Events["WithdrawnFromBin"].ID:
		event := new(traderjoe.TraderJoeV2PairWithdrawnFromBin)
		if err := state.Unpack(event, "WithdrawnFromBin", p.Abi, log); err != nil {
			return nil, err
		}
		amount := new(big.Int).Lsh(event.AmountY, 128)
		amount = amount.Add(amount, event.AmountX)
		return s.onWithdrawnFromBins([]*big.Int{event.Id}, []*big.Int{amount})

	case v21PairAbi.Events["FlashLoan"].ID:
		// v2 flashloan events don't affect reserves
		event := new(traderjoe.TraderJoeV21PairFlashLoan)
		if err := state.Unpack(event, "FlashLoan", v21PairAbi, log); err != nil {
			return nil, err
		}
		return s.onV21FlashLoan(event.ActiveId, new(big.Int).SetBytes(event.TotalFees[:]), new(big.Int).SetBytes(event.ProtocolFees[:]))

	default:
		return nil, nil
	}
}
