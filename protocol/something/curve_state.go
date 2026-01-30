package something

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/holiman/uint256"
)

var (
	DEFAULT_BPS_DENOMINATOR = constants.U256Pows[4]
)

type curveState struct {
	AssetConfig       *AssetConfig `json:"ac"`
	IsCompleted       bool         `json:"ic"`
	LiquidityMigrated bool         `json:"lm"`
	RTokenReserves    *big.Int     `json:"rtr"`
	VQuoteReserves    *big.Int     `json:"vqr"`
	VTokenReserves    *big.Int     `json:"vtr"`
	RQuoteReserves    *big.Int     `json:"rqr"`
}

type AssetConfig struct {
	TradeFeeBpsNumerator *big.Int `json:"tfbnu"`
}

type curveStateUint256 struct {
	TradeFeeBpsNumerator *abis.Uint256 `json:"ifbnu"`
	IsCompleted          bool          `json:"icu"`
	LiquidityMigrated    bool          `json:"lmu"`
	RTokenReserves       *abis.Uint256 `json:"rtru"`
	VQuoteReserves       *abis.Uint256 `json:"vqru"`
	VTokenReserves       *abis.Uint256 `json:"vtru"`
	RQuoteReserves       *abis.Uint256 `json:"rqru"`
}

func (s curveStateUint256) compute(isSell bool, amountIn *abis.Uint256) *big.Int {
	if (s.IsCompleted && !s.LiquidityMigrated) || s.RTokenReserves.Sign() == 0 {
		return constants.BigZero
	}
	if isSell {
		return s.quoteSell(amountIn).ToBig()
	} else {
		return s.quoteBuy(amountIn).ToBig()
	}
}

func (info curveStateUint256) quoteBuy(quoteGrossIn *abis.Uint256) *abis.Uint256 {
	tradeFeeBpsNumerator := info.TradeFeeBpsNumerator

	quoteNetMax := _netFromGross(
		quoteGrossIn,
		DEFAULT_BPS_DENOMINATOR,
		tradeFeeBpsNumerator,
	)
	out_try := _fullFillOutcome(
		info.VQuoteReserves,
		info.VTokenReserves,
		quoteNetMax,
	)
	if out_try.Cmp(info.RTokenReserves) <= 0 {
		if out_try.Sign() == 0 {
			return constants.U256Zero
		}
		return out_try
	}
	// 2) Partial fill: buy all remaining rTokenReserves (if any)
	if info.RTokenReserves.Sign() == 0 {
		return constants.U256Zero
	}
	results := _forExactTokensBuyAllRemaining(
		info.VQuoteReserves,
		info.VTokenReserves,
		info.RTokenReserves,
		DEFAULT_BPS_DENOMINATOR,
		tradeFeeBpsNumerator,
	)
	//quoteNetNeeded := results[0]
	quoteGrossNeeded := results[1]

	if quoteGrossNeeded.Cmp(quoteGrossIn) > 0 {
		return constants.U256Zero
	}

	tokensOut := info.RTokenReserves
	//quoteGrossUsed := quoteGrossNeeded
	//quoteRefund = quoteGrossIn - quoteGrossNeeded
	//feeCollected = quoteGrossNeeded - quoteNetNeeded // fee = grossUsed - netUsed
	//return (tokensOut, quoteGrossUsed, quoteRefund, feeCollected);
	return tokensOut
}

func (info curveStateUint256) quoteSell(tokenAmount *abis.Uint256) *abis.Uint256 {
	tradeFeeBpsNumerator := info.TradeFeeBpsNumerator
	vS := info.VQuoteReserves
	vT := info.VTokenReserves
	// Ideal (full) path
	newReserveToken_full := new(abis.Uint256).Add(vT, tokenAmount)
	numerator := new(abis.Uint256).Mul(vS, vT)
	newReserveQuote_full := ceilDiv(numerator, newReserveToken_full)

	grossQuoteOut_full := new(abis.Uint256).Sub(vS, newReserveQuote_full)
	if grossQuoteOut_full.Sign() == 0 {
		return constants.U256Zero
	}
	if grossQuoteOut_full.Cmp(info.RQuoteReserves) <= 0 {
		fee_full := new(abis.Uint256).Div(new(abis.Uint256).Mul(grossQuoteOut_full, tradeFeeBpsNumerator), DEFAULT_BPS_DENOMINATOR)
		return new(abis.Uint256).Sub(grossQuoteOut_full, fee_full)
	}
	grossCap := info.RQuoteReserves
	if grossCap.Sign() == 0 {
		return constants.U256Zero
	}
	// We do not expose tokensAccepted here to keep ABI unchanged
	fee_cap := new(abis.Uint256).Div(new(abis.Uint256).Mul(grossCap, tradeFeeBpsNumerator), DEFAULT_BPS_DENOMINATOR)
	//net_cap := grossCap - fee_cap
	return new(abis.Uint256).Sub(grossCap, fee_cap)

}

func _netFromGross(gross, denom, feeBps *abis.Uint256) *abis.Uint256 {
	df := new(abis.Uint256).Sub(denom, feeBps)
	fee := new(abis.Uint256).Mul(gross, df)
	return fee.Div(fee, denom)
}

func _fullFillOutcome(vS, vT, quoteNet *abis.Uint256) *abis.Uint256 {
	newS := new(abis.Uint256).Add(vS, quoteNet)
	// Round newT up so that any dust stays inside the protocol.
	//newT = mulDivUp(vS, vT, newS);
	newT := mulDivUp(vS, vT, newS)
	//outAmt = vT - newT;
	return new(abis.Uint256).Sub(vT, newT)
}

func mulDivUp(x, y, d *abis.Uint256) *abis.Uint256 {
	r := new(abis.Uint256).Mul(x, y)
	if r.Sign() != 0 {
		r = r.Sub(r, constants.U256One).Div(r, d).Add(r, constants.U256One)
	}
	return r
}

func _forExactTokensBuyAllRemaining(vS, vT, rToken, bpsDen, feeBps *abis.Uint256) []*abis.Uint256 {
	_newT := new(abis.Uint256).Sub(vT, rToken)
	vv := new(abis.Uint256).Mul(vS, vT)
	vv.Add(vv, _newT)
	vv.Sub(vv, constants.U256One)
	_newS := vv.Div(vv, _newT)
	_net := _newS.Sub(_newS, vS)

	quoteNetNeeded := _net
	//newS = _newS;
	//newT = _newT;
	nb := new(abis.Uint256).Mul(_net, bpsDen)
	bf := new(abis.Uint256).Sub(bpsDen, feeBps)
	//bf.Sub(bf, constants.U256One)
	nb.Add(nb, new(abis.Uint256).Sub(bf, constants.U256One))
	quoteGrossNeeded := nb.Div(nb, bf)
	return []*abis.Uint256{quoteNetNeeded, quoteGrossNeeded}
}

func ceilDiv(a, b *abis.Uint256) *abis.Uint256 {
	if a.Sign() == 0 {
		return constants.U256Zero
	} else {
		return new(abis.Uint256).Add(new(abis.Uint256).Div(new(abis.Uint256).Sub(a, constants.U256One), b), constants.U256One)
	}
}

func (cs curveState) toUint256() curveStateUint256 {
	return curveStateUint256{
		TradeFeeBpsNumerator: uint256.MustFromBig(cs.AssetConfig.TradeFeeBpsNumerator),
		IsCompleted:          cs.IsCompleted,
		LiquidityMigrated:    cs.LiquidityMigrated,
		RTokenReserves:       uint256.MustFromBig(cs.RTokenReserves),
		VQuoteReserves:       uint256.MustFromBig(cs.VQuoteReserves),
		VTokenReserves:       uint256.MustFromBig(cs.VTokenReserves),
		RQuoteReserves:       uint256.MustFromBig(cs.RQuoteReserves),
	}
}
