package ambient

import (
	"math/big"

	"backend.v3/pkg/solidity"
)

func (s *ambientState) seekMezzanineSpill(borderTick Tick, upper bool) Tick {
	if upper && borderTick == solidity.MaxInt24 {
		return solidity.MaxInt24
	}
	if !upper && borderTick == solidity.MinInt24 {
		return solidity.MinInt24
	}

	lobbyBorder, mezzBorder := borderTick.rootsForBorder(upper)
	pin, spills := s.seekAtTerminus(lobbyBorder, mezzBorder, upper)
	if !spills {
		return pin
	}

	pin, spills = s.seekAtMezzanine(lobbyBorder, mezzBorder, upper)
	if !spills {
		return pin
	}
	return s.seekOverLobby(lobbyBorder, upper)
}

func (s *ambientState) seekAtTerminus(lobbyBit uint8, mezzBit uint8, upper bool) (Tick, bool) {
	mezzIdx := weldLobbyMezzanine(uncastBitmapIndex(lobbyBit), mezzBit)
	neighborBitmap, ok := s.Terminus[mezzIdx]
	if !ok {
		neighborBitmap = new(big.Int)
	}

	termBit, spills := bitAfterTruncate(neighborBitmap, 0, upper)
	if spills {
		return 0, true
	}
	return weldLobbyMezzanineTerminus(uncastBitmapIndex(lobbyBit), mezzBit, termBit), false
}

func (s *ambientState) seekAtMezzanine(lobbyBit uint8, mezzBorder uint8, upper bool) (Tick, bool) {
	neighborMezz, ok := s.Mezzanine[uncastBitmapIndex(lobbyBit)]
	if !ok {
		neighborMezz = new(big.Int)
	}
	mezzShift := bitRelate(mezzBorder, upper)
	mezzBit, spills := bitAfterTruncate(neighborMezz, uint16(mezzShift), upper)
	if spills {
		return 0, true
	}
	return s.seekAtTerminus(lobbyBit, mezzBit, upper)
}

func (s *ambientState) seekOverLobby(lobbyBit uint8, upper bool) Tick {
	if upper {
		return s.seekLobbyUp(lobbyBit)
	}

	return s.seekLobbyDown(lobbyBit)
}

func (s *ambientState) seekLobbyUp(lobbyBit uint8) Tick {
	for i := lobbyBit + 1; i > 0; i++ {
		tick, spills := s.seekAtMezzanine(i, 0, true)
		if !spills {
			return tick
		}
	}
	return zeroTick(true)
}

func (s *ambientState) seekLobbyDown(lobbyBit uint8) Tick {
	for i := lobbyBit - 1; i < 255; i-- {
		tick, spills := s.seekAtMezzanine(i, 255, false)
		if !spills {
			return tick
		}
	}
	return zeroTick(false)
}

func spillBit(terminus *big.Int, upper bool, spills bool) bool {
	if upper {
		return spills
	} else if bump := bitSet(terminus, 0); bump {
		return false
	}
	return spills
}

func spillOverPin(upper bool, mezzanine int16) Tick {
	if upper {
		if mezzanine == zeroMezzanine(upper) {
			return zeroTick(upper)
		}
		return weldMezzanineTerminus(mezzanine+1, zeroTerminus(!upper))
	}
	return weldMezzanineTerminus(mezzanine, 0)
}
