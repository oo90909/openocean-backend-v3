package traderjoe

import (
	"encoding/json"
	"math/big"
	"slices"
	"time"

	"backend.v3/constants"
	"backend.v3/state"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
)

type traderJoeFee struct {
	BaseFactor               uint16   `json:"bf"`
	FilterPeriod             uint16   `json:"fp"`
	DecayPeriod              uint16   `json:"dp"`
	ReductionFactor          uint16   `json:"rf"`
	VariableFeeControl       *big.Int `json:"vfc"`
	ProtocolShare            uint16   `json:"ps"`
	MaxVolatilityAccumulator *big.Int `json:"mva"`
	VolatilityAccumulator    *big.Int `json:"va"`
	VolatilityReference      *big.Int `json:"vr"`
	IdReference              *big.Int `json:"ir"`
	TimeOfLastUpdate         *big.Int `json:"ts"`
}

func (f *traderJoeFee) clone() *traderJoeFee {
	return &traderJoeFee{
		BaseFactor:               f.BaseFactor,
		FilterPeriod:             f.FilterPeriod,
		DecayPeriod:              f.DecayPeriod,
		ReductionFactor:          f.ReductionFactor,
		VariableFeeControl:       f.VariableFeeControl,
		ProtocolShare:            f.ProtocolShare,
		MaxVolatilityAccumulator: f.MaxVolatilityAccumulator,
		VolatilityAccumulator:    f.VolatilityAccumulator,
		VolatilityReference:      f.VolatilityReference,
		IdReference:              f.IdReference,
		TimeOfLastUpdate:         f.TimeOfLastUpdate,
	}
}

func (f *traderJoeFee) updateReferences(activeId *big.Int, ts int64) *traderJoeFee {
	if ts == 0 {
		ts = time.Now().Unix()
	}
	delta := ts - f.TimeOfLastUpdate.Int64()

	if delta >= int64(f.FilterPeriod) || f.TimeOfLastUpdate.Sign() == 0 {
		f.IdReference = activeId
		if delta < int64(f.DecayPeriod) {
			v := new(big.Int).Mul(new(big.Int).SetUint64(uint64(f.ReductionFactor)), f.VolatilityAccumulator)
			f.VolatilityReference = v.Div(v, basisPointMax)
		} else {
			f.VolatilityReference = constants.BigZero
		}
	}
	f.TimeOfLastUpdate = big.NewInt(ts)
	return f
}

func (f *traderJoeFee) updateVolatilityAccumulator(activeId *big.Int) *traderJoeFee {
	v := new(big.Int).Sub(activeId, f.IdReference)
	v = v.Abs(v).Mul(v, basisPointMax).Add(v, f.VolatilityReference)
	f.VolatilityAccumulator = math.BigMin(v, f.MaxVolatilityAccumulator)
	return f
}

func (f *traderJoeFee) baseFee(binStep uint64) *big.Int {
	fee := new(big.Int).SetUint64(binStep)
	return fee.Mul(new(big.Int).SetUint64(uint64(f.BaseFactor)), fee).Mul(fee, constants.BigPows[10])
}

func (f *traderJoeFee) variableFee(binStep uint64) *big.Int {
	fee := new(big.Int)
	if f.VariableFeeControl.Sign() != 0 {
		prod := new(big.Int).Mul(f.VolatilityAccumulator, new(big.Int).SetUint64(binStep))
		fee = fee.Mul(prod, prod).Mul(fee, f.VariableFeeControl).Add(fee, big.NewInt(99)).Div(fee, big.NewInt(100))
	}
	return fee
}

func (f *traderJoeFee) totalFee(binStep uint64) *big.Int {
	return new(big.Int).Add(f.baseFee(binStep), f.variableFee(binStep))
}

func feeAmount(amount, totalFee *big.Int) *big.Int {
	denominator := new(big.Int).Sub(precision, totalFee)
	fee := new(big.Int).Mul(amount, totalFee)
	return fee.Add(fee, denominator).Sub(fee, constants.BigOne).Div(fee, denominator)
}

func feeAmountFrom(amountWithFee, totalFee *big.Int) *big.Int {
	fee := new(big.Int).Mul(amountWithFee, totalFee)
	return fee.Add(fee, precision).Sub(fee, constants.BigOne).Div(fee, precision)
}

type traderJoeBin struct {
	Id       *big.Int `json:"id"`
	ReserveX *big.Int `json:"rsvx"`
	ReserveY *big.Int `json:"rsvy"`
}

func (bin *traderJoeBin) notEmpty(swapForY bool) bool {
	if swapForY {
		return bin.ReserveY.Sign() > 0
	}
	return bin.ReserveX.Sign() > 0
}

func (bin *traderJoeBin) getAmounts(totalFee *big.Int, activeId *big.Int, binStep uint64, swapForY bool, input *big.Int) (in *big.Int, out *big.Int, fee *big.Int) {
	price := priceFromId(activeId, binStep)
	var reserve, maxIn *big.Int
	if swapForY {
		reserve = new(big.Int).Set(bin.ReserveY)
		maxIn = shiftDivRoundUp(reserve, price, scaleOffset)
	} else {
		reserve = new(big.Int).Set(bin.ReserveX)
		maxIn = mulShiftRoundUp(reserve, price, scaleOffset)
	}

	maxFee := feeAmount(maxIn, totalFee)
	maxIn = maxIn.Add(maxIn, maxFee)

	if input.Cmp(maxIn) >= 0 {
		fee = maxFee
		in = maxIn
		out = reserve
	} else {
		fee = feeAmountFrom(input, totalFee)
		in = input

		out = new(big.Int).Sub(in, fee)
		if swapForY {
			out = mulShiftRoundDown(out, price, scaleOffset)
		} else {
			out = shiftDivRoundDown(out, price, scaleOffset)
		}
		if out.Cmp(reserve) > 0 {
			out = reserve
		}
	}
	return
}

type traderJoeBins struct {
	bins    []traderJoeBin
	binmaps map[int64]int
}

func asTraderJoeBins(bins []traderJoeBin) *traderJoeBins {
	value := &traderJoeBins{bins: bins}
	value.binmaps = make(map[int64]int)
	for i := range value.bins {
		value.binmaps[value.bins[i].Id.Int64()] = i
	}
	return value
}

func (bins *traderJoeBins) find(id *big.Int, swapForY, active bool) (bin traderJoeBin, ok bool) {
	current, ok := bins.binmaps[id.Int64()]
	if !ok {
		return
	}
	if active {
		return bins.bins[current], true
	}
	if swapForY {
		current--
		if current >= 0 {
			return bins.bins[current], true
		}
	} else {
		current++
		if current < len(bins.bins) {
			return bins.bins[current], true
		}
	}
	return
}

func (bins *traderJoeBins) MarshalJSON() ([]byte, error) {
	return json.Marshal(bins.bins)
}

func (bins *traderJoeBins) UnmarshalJSON(data []byte) error {
	var v []traderJoeBin
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	bins.bins = make([]traderJoeBin, 0)
	bins.binmaps = make(map[int64]int)
	for i := range v {
		if v[i].Id != nil {
			bins.bins = append(bins.bins, v[i])
			bins.binmaps[v[i].Id.Int64()] = i
		}
	}
	return nil
}

type traderJoeState struct {
	BinStep  uint64         `json:"step"`
	ActiveId *big.Int       `json:"id"`
	Reversed bool           `json:"rv"`
	Fee      *traderJoeFee  `json:"f"`
	Bins     *traderJoeBins `json:"bins"`
}

func (s *traderJoeState) compute(swapForY bool, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	f := s.Fee.clone()
	f.updateReferences(s.ActiveId, 0)
	binId := new(big.Int).Set(s.ActiveId)

	amount := new(big.Int).Set(input)
	output = new(big.Int)
	bin, ok := s.Bins.find(binId, swapForY, true)
	if !ok {
		return constants.BigZero
	}
	for {
		if bin.notEmpty(swapForY) {
			f = f.updateVolatilityAccumulator(binId)
			in, out, _ := bin.getAmounts(f.totalFee(s.BinStep), binId, s.BinStep, swapForY, amount)
			amount = amount.Sub(amount, in)
			output = output.Add(output, out)
		}

		if amount.Sign() == 0 {
			break
		}
		bin, ok = s.Bins.find(binId, swapForY, false)
		if !ok {
			return constants.BigZero
		}
		binId = bin.Id
	}
	return
}

func (s *traderJoeState) onDepositedToBins(ids []*big.Int, amounts []*big.Int, header *types.Header) (*traderJoeState, error) {
	if len(ids) != len(amounts) {
		return nil, state.ErrInvalidLogReceived
	}

	current := s.Bins.bins
	deltas := make([]*traderJoeBin, len(ids))
	for i, id := range ids {
		deltas[i] = &traderJoeBin{
			Id:       id,
			ReserveX: new(big.Int).And(amounts[i], mask), // x encoded in lower bits
			ReserveY: new(big.Int).Rsh(amounts[i], 128),  // y encoded in higher bits
		}
	}
	slices.SortStableFunc(deltas, func(a, b *traderJoeBin) int { return a.Id.Cmp(b.Id) }) // TODO maybe already sorted in logs?
	if deltas[0].Id.Cmp(current[0].Id) < 0 || deltas[len(deltas)-1].Id.Cmp(current[len(current)-1].Id) > 0 {
		// bin delta out of bounds
		return nil, state.ErrInvalidLogReceived
	}

	bins := make([]traderJoeBin, 0, len(current)+len(ids))
	f := s.Fee
	for i := range current {
		id := current[i].Id
		j, ok := slices.BinarySearchFunc(deltas, id, func(bin *traderJoeBin, id *big.Int) int { return bin.Id.Cmp(id) })
		if ok || j > 0 {
			if ok {
				j = j + 1
			}
			for _, delta := range deltas[:j] {
				if id.Cmp(delta.Id) == 0 {
					// update the bin, if `ok` this branch will always meet
					bins = append(bins, traderJoeBin{
						Id:       id,
						ReserveX: new(big.Int).Add(current[i].ReserveX, delta.ReserveX),
						ReserveY: new(big.Int).Add(current[i].ReserveY, delta.ReserveY),
					})
					if id.Cmp(s.ActiveId) == 0 && f != nil {
						f = f.clone().updateReferences(s.ActiveId, int64(header.Time)).updateVolatilityAccumulator(s.ActiveId)
					}
				} else {
					// insert the bin
					bins = append(bins, *delta)
				}
			}
			if !ok {
				bins = append(bins, current[i])
			}
			deltas = deltas[j:]
		} else {
			bins = append(bins, current[i])
		}
	}

	return &traderJoeState{
		BinStep:  s.BinStep,
		ActiveId: s.ActiveId,
		Reversed: s.Reversed,
		Fee:      f,
		Bins:     asTraderJoeBins(bins),
	}, nil
}

func (s *traderJoeState) onWithdrawnFromBins(ids []*big.Int, amounts []*big.Int) (*traderJoeState, error) {
	if len(ids) != len(amounts) {
		return nil, state.ErrInvalidLogReceived
	}
	m := make(map[uint64]*big.Int)
	for i, id := range ids {
		m[id.Uint64()] = amounts[i]
	}

	current := s.Bins.bins
	bins := make([]traderJoeBin, len(current))
	for i := range current {
		id := current[i].Id
		if amount, ok := m[id.Uint64()]; ok {
			reserveX := new(big.Int).And(amount, mask)
			reserveY := new(big.Int).Rsh(amount, 128)
			bins[i].Id = id
			bins[i].ReserveX = reserveX.Sub(current[i].ReserveX, reserveX)
			bins[i].ReserveY = reserveY.Sub(current[i].ReserveY, reserveY)
		} else {
			bins[i].Id = id
			bins[i].ReserveX = current[i].ReserveX
			bins[i].ReserveY = current[i].ReserveY
		}
	}

	return &traderJoeState{
		BinStep:  s.BinStep,
		ActiveId: s.ActiveId,
		Reversed: s.Reversed,
		Fee:      s.Fee,
		Bins:     asTraderJoeBins(bins),
	}, nil
}

func (s *traderJoeState) onV21FlashLoan(activeId, totalFees, protocolFees *big.Int) (*traderJoeState, error) {
	if s.ActiveId.Cmp(activeId) != 0 {
		return nil, state.ErrInvalidLogReceived
	}
	feeX := new(big.Int).Sub(new(big.Int).And(totalFees, mask), new(big.Int).And(protocolFees, mask))
	feeY := new(big.Int).Sub(new(big.Int).Rsh(totalFees, 128), new(big.Int).Rsh(protocolFees, 128))

	current := s.Bins.bins
	bins := make([]traderJoeBin, len(current))
	for i := range current {
		if current[i].Id.Cmp(activeId) == 0 {
			bins[i].Id = current[i].Id
			bins[i].ReserveX = new(big.Int).Add(current[i].ReserveX, feeX)
			bins[i].ReserveY = new(big.Int).Add(current[i].ReserveY, feeY)
		} else {
			bins[i].Id = current[i].Id
			bins[i].ReserveX = current[i].ReserveX
			bins[i].ReserveY = current[i].ReserveY
		}
	}

	return &traderJoeState{
		BinStep:  s.BinStep,
		ActiveId: s.ActiveId,
		Reversed: s.Reversed,
		Fee:      s.Fee,
		Bins:     asTraderJoeBins(bins),
	}, nil
}

func (s *traderJoeState) onSwaps(ids, amountsIn, amountsOut []*big.Int, activeId, volatilityAccumulator *big.Int, header *types.Header) (*traderJoeState, error) {
	if len(ids) != len(amountsIn) {
		return nil, state.ErrInvalidLogReceived
	}

	current := s.Bins.bins
	if activeId.Cmp(current[0].Id) < 0 || activeId.Cmp(current[len(current)-1].Id) > 0 {
		// bin delta out of bounds
		return nil, state.ErrInvalidLogReceived
	}

	deltas := make([]*traderJoeBin, len(ids))
	for i, id := range ids {
		deltas[i] = &traderJoeBin{
			Id:       id,
			ReserveX: new(big.Int).Sub(new(big.Int).And(amountsIn[i], mask), new(big.Int).And(amountsOut[i], mask)),
			ReserveY: new(big.Int).Sub(new(big.Int).Rsh(amountsIn[i], 128), new(big.Int).Rsh(amountsOut[i], 128)),
		}
	}
	slices.SortStableFunc(deltas, func(a, b *traderJoeBin) int { return a.Id.Cmp(b.Id) })

	bins := make([]traderJoeBin, 0, len(current))
	for i := range current {
		id := current[i].Id
		j, ok := slices.BinarySearchFunc(deltas, id, func(bin *traderJoeBin, id *big.Int) int { return bin.Id.Cmp(id) })
		if ok {
			bins = append(bins, traderJoeBin{
				Id:       id,
				ReserveX: new(big.Int).Add(current[i].ReserveX, deltas[j].ReserveX),
				ReserveY: new(big.Int).Add(current[i].ReserveY, deltas[j].ReserveY),
			})
		} else {
			bins = append(bins, current[i])
		}
	}
	f := s.Fee.clone().updateReferences(s.ActiveId, int64(header.Time))
	f.VolatilityAccumulator = volatilityAccumulator

	return &traderJoeState{
		BinStep:  s.BinStep,
		ActiveId: activeId,
		Reversed: s.Reversed,
		Fee:      f,
		Bins:     asTraderJoeBins(bins),
	}, nil
}
