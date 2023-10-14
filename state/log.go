package state

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type LogSubscriber interface {
	SetTracking(bool)

	Restart(blockNumber uint64) error

	Update(logs []types.Log, blockHeaders map[uint64]*types.Header) error

	Rollback(blockNumber uint64) error

	Invalidate()
}

type LogSubscriberManager interface {
	LatestBlockNumber() uint64

	ActiveChainHeader() *types.Header

	SubscribeToLogs(subscriber LogSubscriber, address common.Address, blockNumber uint64) (LogSubscriber, error)

	GetSubscriber(address common.Address) LogSubscriber
}
