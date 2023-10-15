package state

import (
	"golang.org/x/exp/slices"
)

const maxStateHistoryBlocks = 7

type StateHistroy[S any] struct {
	blockNumbers []uint64 // TODO may use linked list?
	states       map[uint64]S
}

func NewStateHistory[S any]() *StateHistroy[S] {
	return &StateHistroy[S]{blockNumbers: make([]uint64, 0), states: make(map[uint64]S)}
}

func NewStateHistoryWithCapacity[S any](capacity int) *StateHistroy[S] {
	return &StateHistroy[S]{blockNumbers: make([]uint64, 0, capacity), states: make(map[uint64]S, capacity)}
}

func (sh *StateHistroy[S]) Append(blockNumber uint64, state S) bool {
	if _, ok := sh.states[blockNumber]; !ok {
		sh.states[blockNumber] = state
		sh.blockNumbers = append(sh.blockNumbers, blockNumber)
		if idx, found := slices.BinarySearch(sh.blockNumbers, blockNumber); !found {
			slices.Insert(sh.blockNumbers, idx, blockNumber)
		}
		return true
	}
	return false
}

func (sh *StateHistroy[S]) Get(blockNumber uint64) (S, bool) {
	state, ok := sh.states[blockNumber]
	return state, ok
}

func (sh *StateHistroy[S]) GetBefore(blockNumber uint64) (state S, ok bool) {
	for _, bn := range sh.blockNumbers {
		if bn >= blockNumber {
			break
		}
		state = sh.states[bn]
		ok = true
	}
	return
}

func (sh *StateHistroy[S]) Size() int {
	return len(sh.blockNumbers)
}

func (sh *StateHistroy[S]) Delete(blockNumber uint64) bool {
	if _, ok := sh.states[blockNumber]; ok {
		sh.delete(blockNumber)
		return true
	}
	return false
}

func (sh *StateHistroy[S]) DeleteIf(precondition func(uint64) bool) {
	blockNumbers := make([]uint64, len(sh.blockNumbers))
	copy(blockNumbers, sh.blockNumbers)
	for _, blockNumber := range blockNumbers {
		if precondition(blockNumber) {
			sh.delete(blockNumber)
		}
	}
}

func (sh *StateHistroy[S]) DeleteBefore(blockNumber uint64, inclusive bool) uint64 {
	if inclusive {
		blockNumber++
	}
	idx, _ := slices.BinarySearch(sh.blockNumbers, blockNumber)
	for _, bn := range sh.blockNumbers[0:idx] {
		delete(sh.states, bn)
	}
	sh.blockNumbers = sh.blockNumbers[idx:]
	if len(sh.blockNumbers) > 0 {
		return sh.blockNumbers[0]
	}
	return 0
}

func (sh *StateHistroy[S]) DeleteAfter(blockNumber uint64, inclusive bool) uint64 {
	if inclusive && blockNumber > 0 {
		blockNumber--
	}
	idx, found := slices.BinarySearch(sh.blockNumbers, blockNumber)
	if idx < len(sh.blockNumbers) {
		if found {
			idx++
		}
		for _, bn := range sh.blockNumbers[idx:] {
			delete(sh.states, bn)
		}
		sh.blockNumbers = sh.blockNumbers[0:idx]
	}
	if len(sh.blockNumbers) > 0 {
		return sh.blockNumbers[len(sh.blockNumbers)-1]
	}
	return 0
}

func (sh *StateHistroy[S]) delete(blockNumber uint64) {
	delete(sh.states, blockNumber)
	if idx, found := slices.BinarySearch(sh.blockNumbers, blockNumber); found {
		sh.blockNumbers = slices.Delete(sh.blockNumbers, idx, idx+1)
	}
}
