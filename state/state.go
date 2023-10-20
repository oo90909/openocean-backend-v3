package state

import (
	"errors"
	"sync/atomic"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

const maxStateHistoryBlocks = 7

type StatefulLogSubscriber[S any] struct {
	state            atomic.Pointer[S]
	stateBlockNumber atomic.Uint64
	invalid          atomic.Bool
	tracking         atomic.Bool

	// Mandatory
	Manager              BlockManager
	Addresses            []common.Address // addresses for subscription
	StateHistory         *Histroy[*S]
	GenerateState        func(uint64, chan *S) chan error
	ProcessLogFunc       func(*S, *types.Log, *types.Header) (*S, error)
	ProcessBlockLogsFunc func(*S, []*types.Log, *types.Header) (*S, error)
}

type StatefulInitialization[S any] struct {
	State         *S
	Nillable      bool
	ForceGenerate bool
}

func (sls *StatefulLogSubscriber[S]) StaleState() *S {
	return sls.state.Load()
}

func (sls *StatefulLogSubscriber[S]) State(minBlockNumber uint64) *S {
	if sls.invalid.Load() {
		return nil
	}
	if sls.tracking.Load() || sls.stateBlockNumber.Load() >= minBlockNumber {
		return sls.state.Load()
	}
	return nil
}

func (sls *StatefulLogSubscriber[S]) StateBlockNumber() uint64 {
	return sls.stateBlockNumber.Load()
}

func (sls *StatefulLogSubscriber[S]) SetState(state *S, blockNumber uint64) {
	sls.StateHistory.Append(blockNumber, state)
	if sls.state.Load() == nil || blockNumber >= sls.stateBlockNumber.Load() {
		sls.setState(state, blockNumber)
		sls.invalid.Store(false)
	}
	minBlockNumber := sls.stateBlockNumber.Load()
	if minBlockNumber > maxStateHistoryBlocks {
		minBlockNumber = minBlockNumber - maxStateHistoryBlocks
	}
	sls.StateHistory.DeleteBefore(minBlockNumber, false)
}

func (sls *StatefulLogSubscriber[S]) ProcessBlockLogs(state *S, logs []*types.Log, blockHeader *types.Header) (*S, error) {
	if sls.ProcessBlockLogsFunc != nil {
		return sls.ProcessBlockLogsFunc(state, logs, blockHeader)
	}

	// default implementation
	var next *S = nil
	for _, log := range logs {
		ret := state
		if next != nil {
			ret = next
		}
		ret, err := sls.ProcessLog(ret, log, blockHeader)
		if err != nil {
			return nil, err
		}
		if ret != nil {
			next = ret
		}
	}
	return next, nil
}

func (sls *StatefulLogSubscriber[S]) ProcessLog(state *S, log *types.Log, blockHeader *types.Header) (*S, error) {
	if sls.ProcessLogFunc != nil {
		return sls.ProcessLogFunc(state, log, blockHeader)
	}
	return nil, nil
}

// *** may block ***
func (sls *StatefulLogSubscriber[S]) Initialize(blockNumber uint64, option StatefulInitialization[S]) error {
	if option.State != nil || option.Nillable {
		sls.SetState(option.State, blockNumber)
	} else if option.ForceGenerate {
		if state, err := sls.generateState(blockNumber); err != nil {
			return err
		} else {
			sls.SetState(state, blockNumber)
		}
	}
	sls.Manager.SubscribeToLogs(sls, sls.Addresses, blockNumber)
	return nil
}

func (sls *StatefulLogSubscriber[S]) SetTracking(tracking bool) {
	sls.tracking.Store(tracking)
}

func (sls *StatefulLogSubscriber[S]) Restart(blockNumber uint64) error {
	sls.StateHistory.DeleteBefore(blockNumber, false)
	if sls.state.Load() != nil && sls.stateBlockNumber.Load() < blockNumber {
		sls.setState(nil, blockNumber)
	}
	return nil
}

// *** may block ***
func (sls *StatefulLogSubscriber[S]) Update(logs []*types.Log, blockHeaders map[uint64]*types.Header) error {
	for i := 0; i < len(logs); {
		blockNumber := logs[i].BlockNumber
		if logs[i].BlockNumber < blockNumber {
			return errors.New("received blocks out of order")
		}
		blockHeader := blockHeaders[blockNumber]
		if blockHeader == nil {
			return errors.New("missing block header")
		}

		logIndex := logs[i].Index
		j := i + 1
		for j < len(logs) && logs[j].BlockNumber == blockNumber {
			if logs[j].Index <= logIndex {
				return errors.New("received logs out of order")
			}
			logIndex = logs[j].Index
			j++
		}

		if sls.state.Load() == nil && sls.stateBlockNumber.Load() == 0 { // nil state is valid state
			if state, err := sls.generateState(blockNumber); err != nil {
				return err
			} else {
				sls.SetState(state, blockNumber)
			}
		}

		if state, ok := sls.StateHistory.GetBefore(blockNumber); ok {
			next, err := sls.ProcessBlockLogs(state, logs[i:j], blockHeader)
			if err != nil {
				return err
			}
			if next != nil {
				sls.SetState(next, blockNumber)
			}
		}

		i = j
	}

	sls.invalid.Store(false)
	return nil
}

func (sls *StatefulLogSubscriber[S]) Rollback(blockNumber uint64) error {
	if sls.invalid.Load() {
		bn := sls.StateHistory.DeleteAfter(blockNumber, false)
		if bn > 0 {
			state, _ := sls.StateHistory.Get(bn)
			sls.setState(state, bn)
		} else {
			sls.setState(nil, blockNumber)
		}
	} else {
		stateBlockNumber := sls.stateBlockNumber.Load()
		sls.StateHistory.DeleteIf(func(bn uint64) bool {
			return bn > blockNumber && bn != stateBlockNumber
		})
	}
	return nil
}

func (sls *StatefulLogSubscriber[S]) Invalid() bool {
	return sls.invalid.Load()
}

func (sls *StatefulLogSubscriber[S]) Invalidate() {
	sls.invalid.Store(true)
}

func (sls *StatefulLogSubscriber[S]) setState(state *S, blockNumber uint64) {
	sls.state.Store(state)
	sls.stateBlockNumber.Store(blockNumber)
}

func (sls *StatefulLogSubscriber[S]) generateState(blockNumber uint64) (*S, error) {
	ch := make(chan *S)
	errCh := sls.GenerateState(blockNumber, ch)
	select {
	case state := <-ch:
		return state, nil
	case err := <-errCh:
		return nil, err
	}
}
