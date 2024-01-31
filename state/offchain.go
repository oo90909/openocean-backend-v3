package state

import (
	"encoding/json"
	"sync/atomic"
)

type OffchainState[S any] atomic.Pointer[S]

func (os *OffchainState[S]) Get() *S {
	return (*atomic.Pointer[S])(os).Load()
}

func (os *OffchainState[S]) Set(s *S) {
	(*atomic.Pointer[S])(os).Store(s)
}

func (os *OffchainState[S]) MarshalJSON() ([]byte, error) {
	state := (*atomic.Pointer[S])(os).Load()
	if state == nil {
		return nil, nil
	}
	return json.Marshal(state)
}

func (os *OffchainState[S]) UnmarshalJSON(data []byte) error {
	var state S
	err := json.Unmarshal(data, &state)
	if err != nil {
		return err
	}
	(*atomic.Pointer[S])(os).Store(&state)
	return nil
}
