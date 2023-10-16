package state

import (
	"container/list"
)

const maxStateHistoryBlocks = 7

type StateHistroy[S any] struct {
	blockNumbers list.List
	states       map[uint64]S
}

func NewStateHistory[S any]() *StateHistroy[S] {
	return &StateHistroy[S]{states: make(map[uint64]S)}
}

func (sh *StateHistroy[S]) BlockNumbers() []uint64 {
	blockNumbers := make([]uint64, 0)
	for e := sh.blockNumbers.Front(); e != nil; e = e.Next() {
		blockNumbers = append(blockNumbers, e.Value.(uint64))
	}
	return blockNumbers
}

func (sh *StateHistroy[S]) Append(blockNumber uint64, state S) bool {
	if _, ok := sh.states[blockNumber]; !ok {
		sh.states[blockNumber] = state

		if sh.blockNumbers.Len() > 0 {
			bn := sh.blockNumbers.Back().Value.(uint64)
			if bn < blockNumber {
				sh.blockNumbers.PushBack(blockNumber)
				return true
			}
		}

		e := sh.blockNumbers.Front()
		for {
			if e == nil {
				sh.blockNumbers.PushBack(blockNumber)
				break
			} else {
				bn := e.Value.(uint64)
				if bn > blockNumber {
					sh.blockNumbers.InsertBefore(blockNumber, e)
					break
				} else {
					e = e.Next()
				}
			}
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
	for e := sh.blockNumbers.Front(); e != nil; e = e.Next() {
		bn := e.Value.(uint64)
		if bn >= blockNumber {
			break
		}
		state = sh.states[bn]
		ok = true
	}
	return
}

func (sh *StateHistroy[S]) Size() int {
	return sh.blockNumbers.Len()
}

func (sh *StateHistroy[S]) Delete(blockNumber uint64) bool {
	if _, ok := sh.states[blockNumber]; ok {
		sh.DeleteIf(func(bn uint64) bool { return bn == blockNumber })
		return true
	}
	return false
}

func (sh *StateHistroy[S]) DeleteIf(precondition func(uint64) bool) {
	for e := sh.blockNumbers.Front(); e != nil; {
		bn := e.Value.(uint64)
		if precondition(bn) {
			delete(sh.states, bn)
			remove := e
			e = e.Next()
			sh.blockNumbers.Remove(remove)
		} else {
			e = e.Next()
		}
	}
}

func (sh *StateHistroy[S]) DeleteBefore(blockNumber uint64, inclusive bool) uint64 {
	if inclusive {
		blockNumber++
	}
	sh.DeleteIf(func(bn uint64) bool { return bn < blockNumber })
	if sh.blockNumbers.Len() > 0 {
		return sh.blockNumbers.Front().Value.(uint64)
	}
	return 0
}

func (sh *StateHistroy[S]) DeleteAfter(blockNumber uint64, inclusive bool) uint64 {
	if inclusive && blockNumber > 0 {
		blockNumber--
	}
	sh.DeleteIf(func(bn uint64) bool { return bn > blockNumber })
	if sh.blockNumbers.Len() > 0 {
		return sh.blockNumbers.Back().Value.(uint64)
	}
	return 0
}
