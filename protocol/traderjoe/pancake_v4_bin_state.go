package traderjoe

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/protocol/rfq"
	"backend.v3/protocol/uniswap"
	"github.com/ethereum/go-ethereum/core/types"
)

type pancakeV4BinState struct {
	BinStep      uint64                            `json:"step"`
	ActiveId     *big.Int                          `json:"id"`
	ProtocolFees []uniswap.ProtocolFee             `json:"pf"`
	LpFee        *big.Int                          `json:"lf"`
	Bins         *rfq.OffchainState[traderJoeBins] `json:"bins"`

	bins *traderJoeBins
}

func (s *pancakeV4BinState) compute(swapForY bool, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	bins := s.Bins.Get()
	var protocolFee uniswap.ProtocolFee
	if swapForY {
		protocolFee = s.ProtocolFees[0]
	} else {
		protocolFee = s.ProtocolFees[1]
	}
	totalFee := new(big.Int).Mul(new(big.Int).SetUint64(protocolFee.SwapFee(s.LpFee.Uint64())), constants.BigPows[12])
	binId := new(big.Int).Set(s.ActiveId)

	amount := new(big.Int).Set(input)
	output = new(big.Int)
	bin, ok := bins.find(binId, swapForY, true)
	if !ok {
		return constants.BigZero
	}
	for {
		if bin.notEmpty(swapForY) {
			in, out, _ := bin.getAmounts(totalFee, binId, s.BinStep, swapForY, amount)
			amount = amount.Sub(amount, in)
			output = output.Add(output, out)
		}

		if amount.Sign() == 0 {
			break
		}
		bin, ok = bins.find(binId, swapForY, false)
		if !ok {
			return constants.BigZero
		}
		binId = bin.Id
	}
	return
}

func (s *pancakeV4BinState) asTraderJoe() *traderJoeState {
	return &traderJoeState{
		BinStep:  s.BinStep,
		ActiveId: s.ActiveId,
		Bins:     s.Bins.Get(),
	}
}

func (s *pancakeV4BinState) onDonate(binId, amount0, amount1 *big.Int) (*pancakeV4BinState, error) {
	var current []traderJoeBin
	if bins := s.Bins.Get(); bins != nil {
		current = bins.bins
	}
	bins := make([]traderJoeBin, len(current))
	for i := range current {
		bins[i] = current[i]
		if bins[i].Id.Cmp(binId) == 0 {
			bins[i].ReserveX = new(big.Int).Add(bins[i].ReserveX, amount0)
			bins[i].ReserveY = new(big.Int).Add(bins[i].ReserveY, amount1)
		}
	}
	return &pancakeV4BinState{
		BinStep:      s.BinStep,
		ActiveId:     s.ActiveId,
		ProtocolFees: s.ProtocolFees,
		LpFee:        s.LpFee,
		Bins:         s.Bins,
		bins:         asTraderJoeBins(bins),
	}, nil
}

func (s *pancakeV4BinState) onMint(ids []*big.Int, amounts []*big.Int, header *types.Header) (*pancakeV4BinState, error) {
	r, err := s.asTraderJoe().onDepositedToBins(ids, amounts, header)
	if err != nil {
		return nil, err
	}
	return &pancakeV4BinState{
		BinStep:      s.BinStep,
		ActiveId:     s.ActiveId,
		ProtocolFees: s.ProtocolFees,
		LpFee:        s.LpFee,
		Bins:         s.Bins,
		bins:         r.Bins,
	}, nil
}

func (s *pancakeV4BinState) onBurn(ids []*big.Int, amounts []*big.Int) (*pancakeV4BinState, error) {
	r, err := s.asTraderJoe().onWithdrawnFromBins(ids, amounts)
	if err != nil {
		return nil, err
	}
	return &pancakeV4BinState{
		BinStep:      s.BinStep,
		ActiveId:     s.ActiveId,
		ProtocolFees: s.ProtocolFees,
		LpFee:        s.LpFee,
		Bins:         s.Bins,
		bins:         r.Bins,
	}, nil
}
