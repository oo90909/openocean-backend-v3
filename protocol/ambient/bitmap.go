package ambient

import (
	gomath "math"
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	umath "backend.v3/protocol/uniswap/math"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/holiman/uint256"
)

func weldLobbyMezzanineTerminus(lobby int8, mezzanine uint8, terminus uint8) Tick {
	return (Tick(lobby) << 16) + (Tick(mezzanine) << 8) + Tick(terminus)
}

func weldLobbyMezzanine(lobby int8, mezzanine uint8) int16 {
	return (int16(lobby) << 8) + int16(uint16(mezzanine))
}

func castBitmapIndex(x int8) uint8 {
	if x >= 0 {
		return uint8(x) + 128
	}
	return uint8(uint16(int16(x) + 128))
}

func uncastBitmapIndex(x uint8) int8 {
	if x < 128 {
		return int8(int16(x) - 128)
	}
	return int8(x - 128)
}

func bitAfterTruncate(bitmap *big.Int, shift uint16, right bool) (uint8, bool) {
	bitmap = truncateBitmap(bitmap, shift, right)
	spills := bitmap.Cmp(constants.BigZero) == 0
	var bit int64
	var err error
	if !spills {
		if right {
			bit, err = umath.LeastSignificantBit(uint256.MustFromBig(bitmap))
		} else {
			bit, err = umath.MostSignificantBit(uint256.MustFromBig(bitmap))
		}
		if err != nil {
			panic(err)
		}
	}
	return uint8(bit), spills
}

func truncateBitmap(bitmap *big.Int, shift uint16, right bool) *big.Int {
	res := new(big.Int).Set(bitmap)
	if right {
		return res.Rsh(res, uint(shift)).Lsh(res, uint(shift))
	}
	return res.Rsh(math.U256(res.Lsh(res, uint(shift))), uint(shift))
}

func zeroTick(upper bool) Tick {
	if upper {
		return solidity.MaxInt24
	}
	return solidity.MinInt24
}

func bitSet(bitmap *big.Int, pos uint8) bool {
	idx, spill := bitAfterTruncate(bitmap, uint16(pos), true)
	return !spill && idx == pos
}

func zeroMezzanine(upper bool) int16 {
	if upper {
		return gomath.MaxInt16
	}
	return gomath.MinInt16
}

func zeroTerminus(upper bool) uint8 {
	if upper {
		return gomath.MaxUint8
	}
	return 0
}

func weldMezzanineTerminus(mezzanine int16, terminus uint8) Tick {
	return (Tick(mezzanine) << 8) + Tick(terminus)
}

func bitRelate(bit uint8, upper bool) uint8 {
	if upper {
		return bit
	}
	return 255 - bit
}
