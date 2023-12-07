package multicall

import "sync"

type MulticallMutex struct {
	m sync.Map
	v struct{}
}

func (mm *MulticallMutex) TryLock(id string) bool {
	_, loaded := mm.m.LoadOrStore(id, mm.v)
	return !loaded
}

func (mm *MulticallMutex) Locked(id string) bool {
	_, ok := mm.m.Load(id)
	return ok
}

func (mm *MulticallMutex) Unlock(id string) {
	mm.m.Delete(id)
}

func (mm *MulticallMutex) UnlockAll(ids ...string) {
	for _, id := range ids {
		mm.m.Delete(id)
	}
}
