package bancor

import (
	"errors"
	"fmt"
	"math/big"

	"backend.v3/abis/generated/bancor"
	"backend.v3/constants"
	"backend.v3/token"
)

var (
	one         = u256(new(big.Int).Lsh(constants.BigOne, 48))
	errOverflow = errors.New("overflow")
	errDisabled = errors.New("order disabled")
	ppm         = big.NewInt(1000000)
)

type bancorCarbonState struct {
	Strategy *strategy `json:"st"`
	Fee      *big.Int  `json:"fee"`
	Deleted  bool      `json:"del"`
}

func (s *bancorCarbonState) compute(from, to token.Token, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()
	order := s.Strategy.Orders[1]
	if from.SortsBefore(to) == s.Strategy.Inverted {
		order = s.Strategy.Orders[0]
	}
	if order.Y.Cmp(constants.BigZero) == 0 {
		return constants.BigZero
	}
	output, err := order.singleTradeActionSourceAndTargetAmounts(input)
	if err != nil || order.Y.Cmp(output) < 0 {
		return constants.BigZero
	}
	output, err = mulDivF(output, new(big.Int).Sub(ppm, s.Fee), ppm)
	if err != nil {
		return constants.BigZero
	}
	return output
}

type strategy struct {
	Id       *big.Int  `json:"id"`
	Inverted bool      `json:"inv"`
	Orders   [2]*order `json:"orders"`
}

func bancorCarbonId(protocolName string, strategyId *big.Int) string {
	return fmt.Sprint(protocolName, "-", strategyId)
}

func fromBancorStrategy(st *bancor.Strategy) *strategy {
	return &strategy{
		Id:       st.Id,
		Inverted: st.Tokens[0].Cmp(st.Tokens[1]) > 0,
		Orders: [2]*order{
			{Y: st.Orders[0].Y, Z: st.Orders[0].Z, A: st.Orders[0].A, B: st.Orders[0].B},
			{Y: st.Orders[1].Y, Z: st.Orders[1].Z, A: st.Orders[1].A, B: st.Orders[1].B},
		},
	}
}

type order struct {
	Y *big.Int `json:"y"`
	Z *big.Int `json:"z"`
	A uint64   `json:"a"`
	B uint64   `json:"b"`
}

func expandRate(rate uint64) *big.Int {
	// (rate % ONE) << (rate / ONE)
	r := new(big.Int).Mod(new(big.Int).SetUint64(rate), one)
	return r.Lsh(r, uint(rate/one.Uint64()))
}

func (o *order) singleTradeActionSourceAndTargetAmounts(input *big.Int) (*big.Int, error) {
	y := o.Y
	z := o.Z
	a := expandRate(o.A)
	b := expandRate(o.B)
	return calculateTradeTargetAmount(input, y, z, a, b)
}
