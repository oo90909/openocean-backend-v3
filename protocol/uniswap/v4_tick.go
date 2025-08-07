package uniswap

import (
	"encoding/json"
	gomath "math"
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	ke "backend.v3/protocol/kyber/entities"
	"backend.v3/protocol/uniswap/math"
	"github.com/holiman/uint256"
)

type UniswapV4Ticks struct {
	ticks   ke.Ticks
	bitmaps map[int16]*big.Int
	tickmap map[int]int
}

func AsUniswapV4Ticks(ticks ke.Ticks) *UniswapV4Ticks {
	v := &UniswapV4Ticks{ticks: ticks}
	return v
}

func (ticks *UniswapV4Ticks) Ensure(tickSpacing int) *UniswapV4Ticks {
	ticks.bitmaps = make(map[int16]*big.Int)
	ticks.tickmap = make(map[int]int)

	for i, v := range ticks.ticks {
		tick := int(v.Index.Int64())
		compressed := tick / tickSpacing
		if tick < 0 && tick%tickSpacing != 0 {
			compressed--
		}

		word, bit := position(compressed)
		bitmap, ok := ticks.bitmaps[word]
		if !ok {
			bitmap = new(big.Int)
		}
		mask := new(big.Int).Lsh(constants.BigOne, uint(bit))
		ticks.bitmaps[word] = bitmap.Xor(bitmap, mask)

		ticks.tickmap[tick] = i
	}

	return ticks
}

func (ticks *UniswapV4Ticks) NextInitializedTickWithinOneWord(tick int, tickSpacing int, lte bool) (next int, initialized bool, err error) {
	compressed := tick / tickSpacing
	if tick < 0 && tick%tickSpacing != 0 {
		compressed--
	}

	var bitmap *abis.Uint256
	if lte {
		wordPos, bitPos := position(compressed)
		v, ok := ticks.bitmaps[wordPos]
		if ok {
			bitmap = uint256.MustFromBig(v)
		} else {
			bitmap = new(abis.Uint256)
		}
		// (1 << bitPos) - 1 + (1 << bitPos)
		mask := new(abis.Uint256).Lsh(constants.U256One, uint(bitPos))
		mask = mask.Mul(mask, constants.U256Two).SubUint64(mask, 1)
		masked := mask.And(bitmap, mask)

		initialized = masked.Sign() != 0
		if initialized {
			msb, _ := math.MostSignificantBit(masked)
			next = (compressed - (int(bitPos) - int(msb))) * tickSpacing
		} else {
			next = (compressed - int(bitPos)) * tickSpacing
		}
	} else {
		wordPos, bitPos := position(compressed + 1)
		v, ok := ticks.bitmaps[wordPos]
		if ok {
			bitmap = uint256.MustFromBig(v)
		} else {
			bitmap = new(abis.Uint256)
		}
		// ~((1 << bitPos) - 1)
		mask := new(abis.Uint256).Lsh(constants.U256One, uint(bitPos))
		mask = mask.SubUint64(mask, 1).Not(mask)
		masked := mask.And(bitmap, mask)

		initialized = masked.Sign() != 0
		if initialized {
			lsb, _ := math.LeastSignificantBit(masked)
			next = (compressed + 1 + int(lsb) - int(bitPos)) * tickSpacing
		} else {
			next = (compressed + 1 + gomath.MaxUint8 - int(bitPos)) * tickSpacing
		}
	}

	return
}

func position(tick int) (int16, uint8) {
	return int16(tick >> 8), uint8(tick % 256)
}

func (ticks *UniswapV4Ticks) Empty() bool {
	return ticks.ticks.Empty()
}

func (ticks *UniswapV4Ticks) GetTick(tick int) (*abis.Uint256, bool) {
	if i, ok := ticks.tickmap[tick]; ok {
		return uint256.MustFromBig(ticks.ticks[i].LiquidityNet), true
	}
	return nil, false
}

func (ticks *UniswapV4Ticks) SqrtPriceX96Limit(zeroForOne bool) (*abis.Uint256, error) {
	return ticks.ticks.SqrtPriceX96Limit(zeroForOne)
}

func (ticks *UniswapV4Ticks) MarshalJSON() ([]byte, error) {
	return json.Marshal(ticks.ticks)
}

func (ticks *UniswapV4Ticks) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &ticks.ticks)
}
