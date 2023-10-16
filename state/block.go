package state

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type LogSubscriber interface {
	SetTracking(bool)

	// Restart indicates that all events up to the given block number will be skipped.
	// When this is called, all states with block number less than the given block number must be discarded.
	Restart(blockNumber uint64) error

	// Update is called to roll forward the state from log events and clear the invalid flag if it has been set.
	// It is assumed that the logs are presented in chronological order.
	// If there are no logs in the array, just clear the invalid flag.
	Update(logs []types.Log, blockHeaders map[uint64]*types.Header) error

	// Rollback will be called on a chain reorganisation prior to updating with new logs.
	//
	// All state corresponding to blocks after the given number must be discarded, except for the most recent state, if the invalid flag isn't still set.
	Rollback(blockNumber uint64) error

	Invalidate()
}

type BlockManager interface {
	LatestBlockNumber() uint64

	ActiveBlockHeader() *types.Header

	SubscribeToLogs(subscriber LogSubscriber, address common.Address, blockNumber uint64) (LogSubscriber, error)

	GetSubscriber(address common.Address) LogSubscriber
}
