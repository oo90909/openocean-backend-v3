package state

import (
	goerrors "errors"
	"sync/atomic"

	"backend.v3/config"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

const maxStateHistoryBlocks = 3

var (
	ErrInvalidLogReceived = goerrors.New("invalid log received")
	ErrSubscirberInvalid  = goerrors.New("subscriber is invalid")
	ErrLogProcessPanic    = goerrors.New("log process panic")
)

type StatefulLogSubscriber[S any] struct {
	state            atomic.Pointer[S]
	stateBlockNumber atomic.Uint64
	valid            atomic.Bool
	tracking         atomic.Bool

	// mandatory
	manager        BlockManager
	addresses      []common.Address // addresses for subscription
	stateHistory   *Histroy[*S]
	processLogFunc func(state *S, log *types.Log, header *types.Header) (*S, error)

	// optional
	ProcessBlockLogsFunc func(state *S, logs []*types.Log, header *types.Header) (*S, error)
	AfterStateSet        func(state *S, blockNumber uint64) // state set callback
	BeforeInvalidate     func() bool                        // invalidation precondition, return false to interrupt invalidation
	AfterInvalidate      func()
	LogSubscriberConfig  LogSubscriberConfig
}

type StatefulInitialization[S any] struct {
	State         *S
	CacheLoaded   bool // whether the state is loaded from cache, e.g. redis
	SkipSubscribe bool
}

func (sls *StatefulLogSubscriber[S]) EnsureStatefulLogSubscriber(manager BlockManager, addresses []common.Address, processLog func(state *S, log *types.Log, header *types.Header) (*S, error)) {
	if len(addresses) > 1 {
		panic("todo: multiple subscribe not supported now")
	}
	sls.manager = manager
	sls.addresses = addresses
	sls.stateHistory = NewHistory[*S]()
	sls.processLogFunc = processLog
}

func (sls *StatefulLogSubscriber[S]) StaleState() *S {
	return sls.state.Load()
}

func (sls *StatefulLogSubscriber[S]) State(minBlockNumber uint64) *S {
	if !sls.valid.Load() {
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
	sls.setStateHistory(state, blockNumber)
	if sls.state.Load() == nil || blockNumber >= sls.stateBlockNumber.Load() {
		sls.setState(state, blockNumber)
		sls.valid.Store(true)
		if sls.AfterStateSet != nil {
			sls.AfterStateSet(state, blockNumber)
		}
	}
}

func (sls *StatefulLogSubscriber[S]) ProcessBlockLogs(state *S, logs []*types.Log, blockHeader *types.Header) (*S, error) {
	if sls.ProcessBlockLogsFunc != nil {
		return sls.ProcessBlockLogsFunc(state, logs, blockHeader)
	}
	// default implementation
	return sls.ProcessLogs(state, logs, blockHeader)
}

func (sls *StatefulLogSubscriber[S]) ProcessLogs(state *S, logs []*types.Log, blockHeader *types.Header) (*S, error) {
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
	if sls.processLogFunc != nil {
		config.GlobalLogger().Trace().Stringer("addr", log.Address).Stringer("hash", log.TxHash).Stringer("log", log.Topics[0]).Msg("processing log")
		s, err := sls.processLogFunc(state, log, blockHeader)
		if err == nil {
			config.EventLogger().Info().Stringer("address", log.Address).Uint64("block", log.BlockNumber).Uint("index", log.Index).Msg("log processed")
		} else {
			config.EventLogger().Error().Stringer("address", log.Address).Uint64("block", log.BlockNumber).Uint("index", log.Index).Err(err).Msg("log process failed")
		}
		return s, err
	}
	return nil, nil
}

// *** may block ***
func (sls *StatefulLogSubscriber[S]) Initialize(blockNumber uint64, option StatefulInitialization[S]) error {
	if option.State != nil {
		if option.CacheLoaded {
			// not clearing the invalid flag and not calling state set callback
			sls.setStateHistory(option.State, blockNumber)
			sls.setState(option.State, blockNumber)
		} else {
			sls.SetState(option.State, blockNumber)
		}
	}
	if config.Slave() || option.SkipSubscribe {
		sls.SetTracking(true)
		return nil
	}
	return sls.manager.SubscribeToLogs(sls, sls.addresses, blockNumber)
}

// *** may block ***
func (sls *StatefulLogSubscriber[S]) Update(logs []*types.Log, blockHeaders map[uint64]*types.Header) (err error) {
	var blockNumber uint64
	defer func() {
		if r := recover(); r != nil {
			config.GlobalLogger().WithLevel(zerolog.PanicLevel).Str("scope", "subscriber").Uint64("block", blockNumber).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			err = ErrLogProcessPanic
		}
	}()
	if sls.valid.Load() {
		for i := 0; i < len(logs); {
			blockNumber = logs[i].BlockNumber
			if logs[i].BlockNumber < blockNumber {
				return goerrors.New("received blocks out of order")
			}
			blockHeader := blockHeaders[blockNumber]
			logIndex := logs[i].Index
			j := i + 1
			for j < len(logs) && logs[j].BlockNumber == blockNumber {
				if logs[j].Index <= logIndex {
					return goerrors.New("received logs out of order")
				}
				logIndex = logs[j].Index
				j++
			}
			if state, ok := sls.stateHistory.GetBefore(blockNumber, sls.LogSubscriberConfig.Serialized); ok {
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
		return nil
	}
	return ErrSubscirberInvalid
}

func (sls *StatefulLogSubscriber[S]) SetTracking(tracking bool) {
	sls.tracking.Store(tracking)
}

func (sls *StatefulLogSubscriber[S]) Invalidate() {
	if sls.BeforeInvalidate == nil || sls.BeforeInvalidate() {
		sls.valid.Store(false)
	}
	if sls.AfterInvalidate != nil {
		sls.AfterInvalidate()
	}
}

func (sls *StatefulLogSubscriber[S]) Invalid() bool {
	return !sls.valid.Load()
}

func (sls *StatefulLogSubscriber[S]) Config() *LogSubscriberConfig {
	return &sls.LogSubscriberConfig
}

func (sls *StatefulLogSubscriber[S]) setStateHistory(state *S, blockNumber uint64) {
	sls.stateHistory.Append(blockNumber, state)
	minBlockNumber := sls.stateBlockNumber.Load()
	if minBlockNumber > maxStateHistoryBlocks {
		minBlockNumber = minBlockNumber - maxStateHistoryBlocks
	}
	sls.stateHistory.DeleteBefore(minBlockNumber, false)
}

func (sls *StatefulLogSubscriber[S]) setState(state *S, blockNumber uint64) {
	sls.state.Store(state)
	sls.stateBlockNumber.Store(blockNumber)
}
