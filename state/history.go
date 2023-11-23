package state

import (
	"container/list"
)

type Histroy[S any] struct {
	blockNumbers list.List
	states       map[uint64]S
}

func NewHistory[S any]() *Histroy[S] {
	return &Histroy[S]{states: make(map[uint64]S)}
}

func (sh *Histroy[S]) First() (uint64, S) {
	first := sh.blockNumbers.Front()
	if first == nil {
		var s S
		return 0, s
	}
	bn := first.Value.(uint64)
	return bn, sh.states[bn]
}

func (sh *Histroy[S]) Last() (uint64, S) {
	last := sh.blockNumbers.Back()
	if last == nil {
		var s S
		return 0, s
	}
	bn := last.Value.(uint64)
	return bn, sh.states[bn]
}

func (sh *Histroy[S]) BlockNumbers() []uint64 {
	blockNumbers := make([]uint64, 0)
	for e := sh.blockNumbers.Front(); e != nil; e = e.Next() {
		blockNumbers = append(blockNumbers, e.Value.(uint64))
	}
	return blockNumbers
}

func (sh *Histroy[S]) Append(blockNumber uint64, state S) {
	if _, ok := sh.states[blockNumber]; !ok {
		sh.states[blockNumber] = state

		if sh.blockNumbers.Len() > 0 {
			bn := sh.blockNumbers.Back().Value.(uint64)
			if bn < blockNumber {
				sh.blockNumbers.PushBack(blockNumber)
				return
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
		return
	}
	sh.states[blockNumber] = state
}

func (sh *Histroy[S]) Get(blockNumber uint64) (S, bool) {
	state, ok := sh.states[blockNumber]
	return state, ok
}

func (sh *Histroy[S]) GetBefore(blockNumber uint64, inclusive bool) (state S, ok bool) {
	for e := sh.blockNumbers.Back(); e != nil; e = e.Prev() {
		bn := e.Value.(uint64)
		if (inclusive && bn <= blockNumber) || (!inclusive && bn < blockNumber) {
			state = sh.states[bn]
			ok = true
			break
		}
	}
	return
}

func (sh *Histroy[S]) Size() int {
	return sh.blockNumbers.Len()
}

func (sh *Histroy[S]) Delete(blockNumber uint64) bool {
	if _, ok := sh.states[blockNumber]; ok {
		sh.DeleteIf(func(bn uint64) bool { return bn == blockNumber })
		return true
	}
	return false
}

func (sh *Histroy[S]) DeleteIf(precondition func(uint64) bool) {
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

func (sh *Histroy[S]) DeleteBefore(blockNumber uint64, inclusive bool) uint64 {
	if inclusive {
		blockNumber++
	}
	sh.DeleteIf(func(bn uint64) bool { return bn < blockNumber })
	if sh.blockNumbers.Len() > 0 {
		return sh.blockNumbers.Front().Value.(uint64)
	}
	return 0
}

func (sh *Histroy[S]) DeleteAfter(blockNumber uint64, inclusive bool) uint64 {
	if inclusive && blockNumber > 0 {
		blockNumber--
	}
	sh.DeleteIf(func(bn uint64) bool { return bn > blockNumber })
	if sh.blockNumbers.Len() > 0 {
		return sh.blockNumbers.Back().Value.(uint64)
	}
	return 0
}
