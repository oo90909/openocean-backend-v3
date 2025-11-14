package clober

import (
	"fmt"
	"math/big"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type cloberV2State struct {
	IsOpened bool           `json:"o"`
	UnitSize *big.Int       `json:"u"`
	Depths   []levelsDepths `json:"d"`
}

type levelsDepths struct {
	Tick       *big.Int `json:"t"`
	UnitAmount *big.Int `json:"u"`
}

func (s *cloberV2State) compute(from, to token.Token, input *big.Int, feePolicy *FeePolicy) *big.Int {
	size := input
	output := big.NewInt(0)
	for _, d := range s.Depths {
		maxAmount := feePolicy.getAmount(size, false)
		if maxAmount.Sign() <= 0 || d.Tick.Cmp(MIN_TICK) < 0 {
			break
		}
		maxAmount = new(big.Int).Div(baseToQuote(d.Tick, maxAmount, false), s.UnitSize)

		var quoteAmount *big.Int
		if maxAmount.Cmp(d.UnitAmount) > 0 {
			quoteAmount = new(big.Int).Mul(d.UnitAmount, s.UnitSize)
		} else {
			quoteAmount = new(big.Int).Mul(maxAmount, s.UnitSize)
		}

		baseAmount := quoteToBase(d.Tick, quoteAmount, true)
		if feePolicy.usesQuote {
			quoteAmount = new(big.Int).Sub(quoteAmount, feePolicy.CalculateFee(quoteAmount, false))
		} else {
			baseAmount = new(big.Int).Add(baseAmount, feePolicy.CalculateFee(baseAmount, false))
		}

		output = output.Add(output, quoteAmount)
		size = size.Sub(size, baseAmount)
	}
	return output
}

func cloberV2Token(t token.Token) common.Address {
	if t.Native() {
		if t.ChainId() == chain.MonadTest || t.ChainId() == chain.Monad {
			return constants.ZeroAddress
		}
		return constants.EthAddress
	}
	return t.Address()
}

func toBig(str string) *big.Int {
	res, _ := new(big.Int).SetString(str, 0)
	return res
}

func baseToQuote(tick, base *big.Int, roundingUp bool) *big.Int {
	y := new(big.Int).Lsh(big.NewInt(1), PRICE_PRECISION)
	price, _ := ToPrice(tick)
	return Divide(new(big.Int).Mul(base, price), y, roundingUp)
}

func quoteToBase(tick, quote *big.Int, roundingUp bool) *big.Int {
	x := new(big.Int).Lsh(quote, PRICE_PRECISION)
	price, _ := ToPrice(tick)
	return Divide(x, price, roundingUp)
}

func cloberV2Id(protocolName string, bookId *big.Int) string {
	return fmt.Sprint(protocolName, "-", bookId)
}
