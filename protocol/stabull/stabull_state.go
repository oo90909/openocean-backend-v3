package stabull

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"github.com/holiman/uint256"
)

type stabullState struct {
	Tokens []*stabullToken `json:"tokens"`
}

type stabullToken struct {
	Curve          curve      `json:"curve"`
	Rate           *big.Int   `json:"r"`
	OracleDecimals uint8      `json:"od"`
	TokenDecimals  uint8      `json:"td"`
	Balances       []*big.Int `json:"bal"`
	Frozen         bool       `json:"fro"`
	Emergency      bool       `json:"em"`
}

type curve struct {
	Alpha   *big.Int `json:"a"`
	Beta    *big.Int `json:"b"`
	Delta   *big.Int `json:"d"`
	Epsilon *big.Int `json:"e"`
	Lambda  *big.Int `json:"l"`
}

type curveInt256 struct {
	Alpha   *abis.Int256
	Beta    *abis.Int256
	Delta   *abis.Int256
	Epsilon *abis.Int256
	Lambda  *abis.Int256
}

// 1 == usdc
func (s *stabullState) compute(i, j int, input *big.Int) (output *big.Int) {
	if s.Tokens[0].Frozen || s.Tokens[0].Emergency {
		return constants.BigZero
	}
	out := s.Tokens[0].Curve.viewOriginSwap(i, j, uint256.MustFromBig(input), s.Tokens)
	output = out.ToBig()
	return
}

func (curve *curve) viewOriginSwap(inputIx, outputIx int, amount *abis.Uint256, assims []*stabullToken) *abis.Uint256 {
	nBals := [2]*abis.Int256{}
	oBals := [2]*abis.Int256{}
	amt_ := new(abis.Int256).Set(Zero)
	oGLiq := new(abis.Int256).Set(Zero)
	nGLiq := new(abis.Int256).Set(Zero)

	for i := range 2 {
		if i != inputIx {
			ib := viewNumeraireBalance(
				uint256.MustFromBig(assims[i].Rate),
				uint256.MustFromBig(assims[0].Balances[i]),
				assims[i].OracleDecimals,
				assims[i].TokenDecimals,
			)
			if ib == nil {
				return constants.U256Zero
			}
			b, err := solidity.ToInt256(ib)
			if err != nil {
				return nil
			}
			nBals[i] = b
			oBals[i] = b
		} else {

			iamt_, ibal := viewNumeraireAmountAndBalance(
				amount,
				uint256.MustFromBig(assims[i].Rate),
				uint256.MustFromBig(assims[0].Balances[i]),
				assims[i].OracleDecimals,
				assims[i].TokenDecimals,
			)
			if iamt_ == nil {
				return constants.U256Zero
			}
			bal, err := solidity.ToInt256(ibal)
			if err != nil {
				return constants.U256Zero
			}
			amt_, err = solidity.ToInt256(iamt_)
			if err != nil {
				return constants.U256Zero
			}
			oBals[i] = bal
			nBals[i] = new(abis.Int256).Add(bal, amt_)

		}
		oGLiq = oGLiq.Add(oGLiq, oBals[i])
		nGLiq = nGLiq.Add(nGLiq, nBals[i])
	}
	nGLiq = new(abis.Int256).Sub(nGLiq, amt_)
	nBals[outputIx] = sub(nBals[outputIx], amt_)
	if nBals[outputIx] == nil {
		return constants.U256Zero
	}

	curveToInt256 := curve.toInt256()
	if curveToInt256 == nil {
		return constants.U256Zero
	}
	amt := curveToInt256.calculateTrade(oGLiq, nGLiq, amt_, outputIx, oBals, nBals)
	epsilon := curveToInt256.Epsilon
	amt = us_mul(amt, new(abis.Int256).Sub(One, epsilon))

	tAmt_ := viewRawAmount(
		abs(amt),
		uint256.MustFromBig(assims[outputIx].Rate),
		assims[outputIx].OracleDecimals,
		assims[outputIx].TokenDecimals,
	)
	return tAmt_
}

func viewNumeraireBalance(rate, balance *abis.Uint256, oracleDecimals, tokenDecimals uint8) *abis.Uint256 {
	if balance.Gt(constants.U256Zero) {
		b := new(abis.Uint256).Mul(balance, rate)
		b.Div(b, constants.U256Pows[oracleDecimals])
		balance = divu(b, constants.U256Pows[tokenDecimals])
		return balance
	}
	return constants.U256Zero
}

func viewNumeraireAmountAndBalance(_amount, rate, _balance *abis.Uint256, oracleDecimals, tokenDecimals uint8) (*abis.Uint256, *abis.Uint256) {
	ar := new(abis.Uint256).Mul(_amount, rate)
	ar.Div(ar, constants.U256Pows[oracleDecimals])
	amount_ := divu(ar, constants.U256Pows[tokenDecimals])

	br := new(abis.Uint256).Mul(_balance, rate)
	br.Div(br, constants.U256Pows[oracleDecimals])
	balance_ := divu(br, constants.U256Pows[tokenDecimals])
	return amount_, balance_
}

func (curve *curveInt256) calculateTrade(oGLiq, nGLiq, amt *abis.Int256, outputIndex int, oBals, nBals [2]*abis.Int256) *abis.Int256 {
	outputAmt := new(abis.Int256).Neg(amt)
	lambda := curve.Lambda
	alpha := curve.Alpha
	omega := curve.calculateFee(oGLiq, oBals)
	if omega == nil {
		return Zero
	}
	var psi *abis.Int256
	for range 32 {
		psi = curve.calculateFee(nGLiq, nBals)
		if psi == nil {
			return Zero
		}

		prevAmount := new(abis.Int256).Set(outputAmt)

		op := new(abis.Int256).Sub(omega, psi)
		if omega.Gte((psi)) {
			op = mul(lambda, op)
		}
		outputAmt = op.Add(op, amt).Neg(op)

		out := new(abis.Int256).Quo(outputAmt, constants.I256Pows[13])
		prev := new(abis.Int256).Quo(prevAmount, constants.I256Pows[13])
		oa := new(abis.Int256).Add(oGLiq, amt)
		nGLiq = oa.Add(oa, outputAmt)

		if out.Cmp(prev) == 0 {
			nBals[outputIndex] = new(abis.Int256).Add(oBals[outputIndex], outputAmt)

			if enforceHalts(oGLiq, nGLiq, oBals, nBals, alpha) == nil {
				return Zero
			}

			if enforceSwapInvariant(oGLiq, omega, nGLiq, psi) == nil {
				return Zero
			}
			return outputAmt
		} else {
			oo := add(oBals[outputIndex], outputAmt)
			if oo == nil {
				return Zero
			}
			nBals[outputIndex] = oo
		}
	}
	return Zero
}

func (curve *curveInt256) calculateFee(oGLiq *abis.Int256, oBals [2]*abis.Int256) *abis.Int256 {
	beta := curve.Beta
	delta := curve.Delta
	length := len(oBals)
	psi := new(abis.Int256).Set(Zero)
	for i := range length {
		ideal := mul(oGLiq, weight) //weights[i] YYYYY
		if ideal == nil {
			return nil
		}
		fee := calculateMicroFee(oBals[i], ideal, beta, delta)
		if fee == nil {
			return nil
		}
		psi = new(abis.Int256).Add(psi, fee)
	}
	return psi
}

func calculateMicroFee(bal, ideal, beta, delta *abis.Int256) *abis.Int256 {
	fee := new(abis.Int256).Set(Zero)
	if bal.Lt(ideal) {
		threshold := mul(ideal, new(abis.Int256).Sub(One, beta))
		if threshold == nil {
			return nil
		}
		if bal.Lt(threshold) {
			feeMargin := new(abis.Int256).Sub(threshold, bal)

			if fee = mul(feeMargin, delta); fee == nil {
				return nil
			}
			if fee = div(fee, ideal); fee == nil {
				return nil
			}
			if fee.Gt(max) {
				fee = max
			}
			if fee = mul(fee, feeMargin); fee == nil {
				return nil
			}
		}
	} else {
		threshold := mul(ideal, new(abis.Int256).Add(One, beta))
		if threshold == nil {
			return nil
		}
		if bal.Gt(threshold) {
			feeMargin := new(abis.Int256).Sub(bal, threshold)

			if fee = mul(feeMargin, delta); fee == nil {
				return nil
			}
			if fee = div(fee, ideal); fee == nil {
				return nil
			}
			if fee.Gt(max) {
				fee = max
			}
			if fee = mul(fee, feeMargin); fee == nil {
				return nil
			}
		}
	}
	return fee
}

func viewRawAmount(amount, rate *abis.Uint256, oracleDecimals, tokenDecimals uint8) *abis.Uint256 {
	mul := mulu(amount, constants.U256Pows[tokenDecimals])
	if mul == nil {
		return constants.U256Zero
	}
	amount_ := mul.Mul(mul, constants.U256Pows[oracleDecimals]).Div(mul, rate)
	return amount_
}

func (curve *curve) toInt256() *curveInt256 {
	curveToInt256 := &curveInt256{}
	beta, err := solidity.ToInt256(uint256.MustFromBig(curve.Beta))
	if err != nil {
		return nil
	}
	curveToInt256.Beta = beta
	delta, err := solidity.ToInt256(uint256.MustFromBig(curve.Delta))
	if err != nil {
		return nil
	}
	curveToInt256.Delta = delta
	alpha, err := solidity.ToInt256(uint256.MustFromBig(curve.Alpha))
	if err != nil {
		return nil
	}
	curveToInt256.Alpha = alpha
	epsilon, err := solidity.ToInt256(uint256.MustFromBig(curve.Epsilon))
	if err != nil {
		return nil
	}
	curveToInt256.Epsilon = epsilon
	lambda, err := solidity.ToInt256(uint256.MustFromBig(curve.Lambda))
	if err != nil {
		return nil
	}
	curveToInt256.Lambda = lambda
	return curveToInt256
}
