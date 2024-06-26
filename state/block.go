package state

import (
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type LogSubscriber interface {
	Update(logs []*types.Log, blockHeaders map[uint64]*types.Header) error

	SetTracking(bool)

	Invalidate()

	Invalid() bool

	StateBlockNumber() uint64
}

type BlockManager interface {
	LatestBlockNumber() uint64

	ActiveBlockHeader() *types.Header

	SubscribeToLogs(subscriber LogSubscriber, addresses []common.Address, blockNumber uint64) error

	GetSubscriber(address common.Address) LogSubscriber

	GetSubscriberFunc(address common.Address, shardingFunc ShardingFunc) LogSubscriber
}

type ShardingFunc func() int

type LogSubscriberConfig struct {
	Serialized    bool // if the log processing should be serialized
	ShardingFunc  ShardingFunc
	Transfers     []token.Token
	Collaterals   []common.Address
	PollingBlocks uint64 // some subscribers has no event emitted, so fallback to a polling process
}

type ConfigurableLogSubscriber interface {
	LogSubscriber

	Config() *LogSubscriberConfig
}
