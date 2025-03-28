package ambient

import (
	"errors"
	"math"
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

const (
	minTick = -665454 // The minimum tick that can be used on any pool.
	maxTick = 831818  // The maximum tick that can be used on any pool.
)

var (
	q64             = new(big.Int).Lsh(constants.BigOne, 64)
	minSqrtRatio    = big.NewInt(65538)                                                    // The sqrt ratio corresponding to the minimum tick that could be used on any pool.
	maxSqrtRatio, _ = new(big.Int).SetString("21267430153580247136652501917186561138", 10) // The sqrt ratio corresponding to the maximum tick that could be used on any pool.
)

var (
	errInvalidTick      = errors.New("invalid tick")
	errInvalidSqrtRatio = errors.New("invalid sqrt ratio")
)

func mulShift(val *big.Int, mulBy *big.Int) *big.Int {
	return val.Mul(val, mulBy).Rsh(val, 128)
}

var (
	sqrtConst1, _  = new(big.Int).SetString("fffcb933bd6fad37aa2d162d1a594001", 16)
	sqrtConst2, _  = new(big.Int).SetString("100000000000000000000000000000000", 16)
	sqrtConst3, _  = new(big.Int).SetString("fff97272373d413259a46990580e213a", 16)
	sqrtConst4, _  = new(big.Int).SetString("fff2e50f5f656932ef12357cf3c7fdcc", 16)
	sqrtConst5, _  = new(big.Int).SetString("ffe5caca7e10e4e61c3624eaa0941cd0", 16)
	sqrtConst6, _  = new(big.Int).SetString("ffcb9843d60f6159c9db58835c926644", 16)
	sqrtConst7, _  = new(big.Int).SetString("ff973b41fa98c081472e6896dfb254c0", 16)
	sqrtConst8, _  = new(big.Int).SetString("ff2ea16466c96a3843ec78b326b52861", 16)
	sqrtConst9, _  = new(big.Int).SetString("fe5dee046a99a2a811c461f1969c3053", 16)
	sqrtConst10, _ = new(big.Int).SetString("fcbe86c7900a88aedcffc83b479aa3a4", 16)
	sqrtConst11, _ = new(big.Int).SetString("f987a7253ac413176f2b074cf7815e54", 16)
	sqrtConst12, _ = new(big.Int).SetString("f3392b0822b70005940c7a398e4b70f3", 16)
	sqrtConst13, _ = new(big.Int).SetString("e7159475a2c29b7443b29c7fa6e889d9", 16)
	sqrtConst14, _ = new(big.Int).SetString("d097f3bdfd2022b8845ad8f792aa5825", 16)
	sqrtConst15, _ = new(big.Int).SetString("a9f746462d870fdf8a65dc1f90e061e5", 16)
	sqrtConst16, _ = new(big.Int).SetString("70d869a156d2a1b890bb3df62baf32f7", 16)
	sqrtConst17, _ = new(big.Int).SetString("31be135f97d08fd981231505542fcfa6", 16)
	sqrtConst18, _ = new(big.Int).SetString("9aa508b5b7a84e1c677de54f3e99bc9", 16)
	sqrtConst19, _ = new(big.Int).SetString("5d6af8dedb81196699c329225ee604", 16)
	sqrtConst20, _ = new(big.Int).SetString("2216e584f5fa1ea926041bedfe98", 16)
	sqrtConst21, _ = new(big.Int).SetString("48a170391f7dc42444e8fa2", 16)
)

func getSqrtRatioAtTick(tick Tick) (*big.Int, error) {
	if tick < minTick || tick > maxTick {
		return nil, errInvalidTick
	}
	absTick := tick
	if tick < 0 {
		absTick = -tick
	}
	var ratio *big.Int
	if absTick&0x1 != 0 {
		ratio = new(big.Int).Set(sqrtConst1)
	} else {
		ratio = new(big.Int).Set(sqrtConst2)
	}
	if (absTick & 0x2) != 0 {
		ratio = mulShift(ratio, sqrtConst3)
	}
	if (absTick & 0x4) != 0 {
		ratio = mulShift(ratio, sqrtConst4)
	}
	if (absTick & 0x8) != 0 {
		ratio = mulShift(ratio, sqrtConst5)
	}
	if (absTick & 0x10) != 0 {
		ratio = mulShift(ratio, sqrtConst6)
	}
	if (absTick & 0x20) != 0 {
		ratio = mulShift(ratio, sqrtConst7)
	}
	if (absTick & 0x40) != 0 {
		ratio = mulShift(ratio, sqrtConst8)
	}
	if (absTick & 0x80) != 0 {
		ratio = mulShift(ratio, sqrtConst9)
	}
	if (absTick & 0x100) != 0 {
		ratio = mulShift(ratio, sqrtConst10)
	}
	if (absTick & 0x200) != 0 {
		ratio = mulShift(ratio, sqrtConst11)
	}
	if (absTick & 0x400) != 0 {
		ratio = mulShift(ratio, sqrtConst12)
	}
	if (absTick & 0x800) != 0 {
		ratio = mulShift(ratio, sqrtConst13)
	}
	if (absTick & 0x1000) != 0 {
		ratio = mulShift(ratio, sqrtConst14)
	}
	if (absTick & 0x2000) != 0 {
		ratio = mulShift(ratio, sqrtConst15)
	}
	if (absTick & 0x4000) != 0 {
		ratio = mulShift(ratio, sqrtConst16)
	}
	if (absTick & 0x8000) != 0 {
		ratio = mulShift(ratio, sqrtConst17)
	}
	if (absTick & 0x10000) != 0 {
		ratio = mulShift(ratio, sqrtConst18)
	}
	if (absTick & 0x20000) != 0 {
		ratio = mulShift(ratio, sqrtConst19)
	}
	if (absTick & 0x40000) != 0 {
		ratio = mulShift(ratio, sqrtConst20)
	}
	if (absTick & 0x80000) != 0 {
		ratio = mulShift(ratio, sqrtConst21)
	}
	if tick > 0 {
		ratio = ratio.Div(abi.MaxUint256, ratio)
	}

	// back to Q64
	if new(big.Int).Rem(ratio, q64).Cmp(constants.BigZero) > 0 {
		return ratio.Div(ratio, q64).Add(ratio, constants.BigOne), nil
	} else {
		return ratio.Div(ratio, q64), nil
	}
}

var (
	magicSqrt10001, _ = new(big.Int).SetString("255738958999603826347141", 10)
	magicTickLow, _   = new(big.Int).SetString("3402992956809132418596140100660247210", 10)
	magicTickHigh, _  = new(big.Int).SetString("291339464771989622907027621153398088495", 10)
)

func getTickAtSqrtRatio(sqrtRatioX64 *big.Int) (Tick, error) {
	if sqrtRatioX64.Cmp(minSqrtRatio) < 0 || sqrtRatioX64.Cmp(maxSqrtRatio) >= 0 {
		return 0, errInvalidSqrtRatio
	}
	ratio := new(big.Int).Lsh(sqrtRatioX64, 64)

	var msb int64
	r := new(big.Int).Set(ratio)
	for i := 7; i >= 0; i-- {
		f := new(big.Int).Lsh(constants.BigOne, uint(math.Pow(2, float64(i))))
		f = f.Sub(f, constants.BigOne)
		if r.Cmp(f) > 0 {
			f.Set(constants.BigOne)
		} else {
			f.Set(constants.BigZero)
		}
		if i > 0 {
			f = f.Lsh(f, uint(i))
		}
		msb = msb | f.Int64()
		r = r.Rsh(r, uint(f.Int64()))
	}

	if msb >= 128 {
		r = ratio.Rsh(ratio, uint(msb-127))
	} else {
		r = ratio.Lsh(ratio, uint(127-msb))
	}

	log2 := new(big.Int).Lsh(big.NewInt(msb-128), 64)

	for i := 0; i < 14; i++ {
		r = r.Mul(r, r).Rsh(r, 127)
		f := new(big.Int).Rsh(r, 128)
		log2 = log2.Or(log2, new(big.Int).Lsh(f, uint(63-i)))
		r = r.Rsh(r, uint(f.Int64()))
	}

	logSqrt10001 := new(big.Int).Mul(log2, magicSqrt10001)

	tickLow := new(big.Int).Rsh(new(big.Int).Sub(logSqrt10001, magicTickLow), 128).Int64()
	tickHigh := new(big.Int).Rsh(new(big.Int).Add(logSqrt10001, magicTickHigh), 128).Int64()

	if tickLow == tickHigh {
		return Tick(tickLow), nil
	}

	sqrtRatio, err := getSqrtRatioAtTick(Tick(tickHigh))
	if err != nil {
		return 0, err
	}
	if sqrtRatio.Cmp(sqrtRatioX64) <= 0 {
		return Tick(tickHigh), nil
	} else {
		return Tick(tickLow), nil
	}
}

type Tick int

func (tick Tick) terminusBit() uint8 {
	return uint8(tick % 256)
}

func (tick Tick) terminusBump(upper bool) uint16 {
	bit := tick.terminusBit()
	var shift uint16
	if upper {
		shift = 1
	}
	return uint16(bitRelate(bit, upper)) + shift
}

func (tick Tick) rootsForBorder(upper bool) (uint8, uint8) {
	pin := tick
	if !upper {
		pin--
	}
	return pin.lobbyBit(), pin.mezzanineBit()
}

func (tick Tick) lobbyKey() int8 {
	return int8(tick >> 16)
}

func (tick Tick) mezzanineKey() int16 {
	return int16(tick >> 8)
}

func (tick Tick) lobbyBit() uint8 {
	return castBitmapIndex(tick.lobbyKey())
}

func (tick Tick) mezzanineBit() uint8 {
	return uint8(uint16(tick.mezzanineKey() % 256))
}

func (tick Tick) finite() bool {
	return tick > solidity.MinInt24 && tick < solidity.MaxInt24
}
