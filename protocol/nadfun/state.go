package nadfun

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/holiman/uint256"
)

type nadFunStateUint256 struct {
	VirtualNative      *abis.Uint256 `json:"vn"`
	VirtualToken       *abis.Uint256 `json:"vt"`
	RealNativeReserves *abis.Uint256 `json:"rnr"`
	RealTokenReserves  *abis.Uint256 `json:"rtr"`
	K                  *abis.Uint256 `json:"k"`
	ProtocolFee        *abis.Uint256 `json:"pf"`
	IsLocked           bool          `json:"il"`
	IsGraduated        bool          `json:"ig"`
	TargetToken        *abis.Uint256 `json:"tt"`
}

func (s nadFunStateUint256) compute(isSell bool, amountIn *abis.Uint256) *big.Int {
	if s.IsLocked || s.IsGraduated {
		return constants.BigZero
	}
	if isSell {
		return s.sell(amountIn).ToBig()
	} else {
		return s.buy(amountIn).ToBig()
	}
}

func (s nadFunStateUint256) buy(amountIn *abis.Uint256) *abis.Uint256 {
	fee := getFeeAmount(amountIn, s.ProtocolFee)
	if fee == nil {
		return constants.U256Zero
	}
	amountInAfterFee := amountIn.Sub(amountIn, fee)

	amountOut := getAmountOut(amountInAfterFee, s.VirtualNative, s.VirtualToken, s.K)
	if amountOut.Sign() == 0 {
		return constants.U256Zero
	}
	newRealTokenReserves := new(abis.Uint256).Sub(s.RealTokenReserves, amountOut)
	if newRealTokenReserves.Lt(s.TargetToken) {
		return constants.U256Zero
	}

	newVirtualNative := new(abis.Uint256).Add(s.VirtualNative, amountInAfterFee)
	newVirtualToken := new(abis.Uint256).Sub(s.VirtualToken, amountOut)
	if err := checkInvariant(newVirtualNative, newVirtualToken, s.K); err != nil {
		return constants.U256Zero
	}
	return amountOut
}

func (s nadFunStateUint256) sell(amountIn *abis.Uint256) *abis.Uint256 {
	amountOut := getAmountOut(amountIn, s.VirtualToken, s.VirtualNative, s.K)
	if amountOut.Sign() == 0 {
		return constants.U256Zero
	}
	if amountOut.Gt(s.RealNativeReserves) {
		return constants.U256Zero
	}
	newVirtualToken := new(abis.Uint256).Add(s.VirtualToken, amountIn)
	newVirtualNative := new(abis.Uint256).Sub(s.VirtualNative, amountOut)
	if err := checkInvariant(newVirtualNative, newVirtualToken, s.K); err != nil {
		return constants.U256Zero
	}
	fee := getFeeAmount(amountOut, s.ProtocolFee)
	if fee == nil {
		return constants.U256Zero
	}
	amountOutAfterFee := amountOut.Sub(amountOut, fee)
	return amountOutAfterFee
}
func getAmountOut(amountIn, reserveIn, reserveOut, k *abis.Uint256) *abis.Uint256 {
	newReserveIn := new(abis.Uint256).Add(reserveIn, amountIn)
	tmp := new(abis.Uint256).Add(k, newReserveIn)
	tmp.Sub(tmp, constants.U256One)
	newReserveOut := tmp.Div(tmp, newReserveIn)

	amountOut := newReserveOut.Sub(reserveOut, newReserveOut)
	if amountOut.IsZero() {
		return constants.U256Zero
	}

	return amountOut
}

func getFeeAmount(amount, protocolFee *abis.Uint256) *abis.Uint256 {
	if protocolFee.IsZero() {
		return nil
	}
	fee, _ := new(abis.Uint256).MulDivOverflow(amount, protocolFee, constants.U256Pows[6])
	if fee.Sign() > 0 {
		return fee
	}
	return nil
}

func checkInvariant(virtualNative, virtualToken, k *abis.Uint256) *abis.Uint256 {
	if new(abis.Uint256).Mul(virtualNative, virtualToken).Lt(k) {
		return constants.U256Zero
	}
	return nil
}

func (ns nadFunState) toUint256() nadFunStateUint256 {
	return nadFunStateUint256{
		IsLocked:           ns.IsLocked,
		IsGraduated:        ns.IsGraduated,
		RealNativeReserves: uint256.MustFromBig(ns.RealNativeReserves),
		RealTokenReserves:  uint256.MustFromBig(ns.RealTokenReserves),
		VirtualNative:      uint256.MustFromBig(ns.VirtualNative),
		VirtualToken:       uint256.MustFromBig(ns.VirtualToken),
		K:                  uint256.MustFromBig(ns.K),
		TargetToken:        uint256.MustFromBig(ns.TargetToken),
		ProtocolFee:        uint256.MustFromBig(ns.ProtocolFee),
	}
}
