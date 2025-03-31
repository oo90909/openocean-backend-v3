package ambient

import (
	"math/big"

	"backend.v3/config"
	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

func (c *curve) clone() *curve {
	return &curve{
		PriceRoot:    new(big.Int).Set(c.PriceRoot),
		AmbientSeeds: new(big.Int).Set(c.AmbientSeeds),
		ConcLiq:      new(big.Int).Set(c.ConcLiq),
		SeedDeflator: c.SeedDeflator,
		ConcGrowth:   c.ConcGrowth,
	}
}

type ambientState struct {
	Hash         common.Hash        `json:"h"`
	Curve        curve              `json:"c"`
	Terminus     map[int16]*big.Int `json:"tb"`
	Mezzanine    map[int8]*big.Int  `json:"mb"`
	Levels       map[int]bookLevel  `json:"l"`
	LowestTick   int                `json:"lt"`
	HighestTick  int                `json:"ht"`
	FeeRate      uint16             `json:"fr"`
	ProtocolTake uint8              `json:"pt"`
}

func (s *ambientState) compute(zeroForOne bool, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			config.GlobalLogger().WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			output = constants.BigZero
		}
	}()

	var limitPrice *big.Int
	if zeroForOne {
		limitPrice, _ = getSqrtRatioAtTick(Tick(s.HighestTick))
	} else {
		limitPrice, _ = getSqrtRatioAtTick(Tick(s.LowestTick))
	}
	base, quote := s.swap(zeroForOne, input, limitPrice)
	if zeroForOne {
		output = new(big.Int).Neg(quote)
	} else {
		output = new(big.Int).Neg(base)
	}
	return math.BigMax(output, constants.BigZero)
}

func (s *ambientState) swap(zeroForOne bool, amount, limitPrice *big.Int) (baseFlow, quoteFlow *big.Int) {
	if zeroForOne == (s.Curve.PriceRoot.Cmp(limitPrice) >= 0) {
		return constants.BigZero, constants.BigZero
	}

	c := s.Curve.clone()
	midTick, err := getTickAtSqrtRatio(c.PriceRoot)
	if err != nil {
		panic(err)
	}

	accum := &pairFlow{
		baseFlow:   new(big.Int),
		quoteFlow:  new(big.Int),
		baseProto:  new(big.Int),
		quoteProto: new(big.Int),
	}
	swap := &swapDirective{
		isBuy:      zeroForOne,
		inBaseQty:  zeroForOne,
		qty:        amount,
		limitPrice: limitPrice,
	}
	p := &swapPool{
		feeRate:      s.FeeRate,
		protocolTake: s.ProtocolTake,
	}

	for doMore := true; doMore; {
		bumpTick, spillsOver := s.pinBitmap(midTick, zeroForOne)
		c.swapToLimit(accum, swap, p, bumpTick)

		doMore = hasSwapLeft(c, swap)
		if doMore {
			if spillsOver {
				liqTick := s.seekMezzanineSpill(bumpTick, swap.isBuy)
				tightSpill := bumpTick == liqTick
				bumpTick = liqTick

				if !tightSpill {
					c.swapToLimit(accum, swap, p, bumpTick)
					doMore = hasSwapLeft(c, swap)
				}
			}
			if doMore {
				midTick = s.adjustTickLiquidity(accum, bumpTick, c, swap)
			}
		}
	}
	return accum.baseFlow, accum.quoteFlow
}

func (s *ambientState) pinBitmap(start Tick, upper bool) (Tick, bool) {
	terminus, ok := s.Terminus[start.mezzanineKey()]
	if !ok {
		terminus = new(big.Int)
	}
	shift := start.terminusBump(upper)
	mezzanine := start.mezzanineKey()

	nextTerm, spills := bitAfterTruncate(terminus, shift, upper)
	spill := spillBit(terminus, upper, spills)

	var next Tick
	if spill {
		next = spillOverPin(upper, mezzanine)
	} else {
		next = weldMezzanineTerminus(mezzanine, nextTerm)
	}
	return next, spill
}

func (s *ambientState) adjustTickLiquidity(accum *pairFlow, bumpTick Tick, c *curve, swap *swapDirective) Tick {
	if !bumpTick.finite() {
		return bumpTick
	}

	level := s.Levels[int(bumpTick)]
	delta := netLotsOnLiquidity(level.BidLots, level.AskLots)
	if !swap.isBuy {
		delta = delta.Neg(delta)
	}
	c.ConcLiq = addDelta(c.ConcLiq, delta)

	paidBase, paidQuote, burnSwap := c.shaveAtBump(swap.inBaseQty, swap.isBuy, swap.qty)
	accum.accumFlow(paidBase, paidQuote)
	swap.qty.Sub(swap.qty, burnSwap)

	if swap.isBuy {
		return bumpTick
	}
	return bumpTick - 1
}
