package state

import (
	"cmp"
	"container/list"
	"context"
	goerrors "errors"
	"math/big"
	goslices "slices"
	"sync"
	"sync/atomic"
	"time"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type ShardingBlockManangerConfig struct {
	ChainId         chain.ChainId
	Ws              *ethclient.Client
	C               *ethclient.Client
	PollingInterval time.Duration
	PollingHeaders  bool
	Shards          int
}

type ShardingBlockManager struct {
	logger zerolog.Logger

	ws *ethclient.Client
	c  *ethclient.Client

	// for dispatch
	dispatchers   []*logSubscriberDispatcher
	header        atomic.Pointer[types.Header]
	headerChan    chan *types.Header
	logChan       chan types.Log
	errChan       chan error
	shardingFuncs sync.Map
	transfers     sync.Map
	collaterals   sync.Map

	// for polling
	poller          sync.Once
	pollingInterval time.Duration
	pollingHeaders  bool
	pollingCapacity int
	subscribed      set.Set[common.Address]
	blockSpeed      time.Duration
}

func NewShardingBlockManager(conf ShardingBlockManangerConfig) *ShardingBlockManager {
	if conf.PollingHeaders && conf.PollingInterval == 0 {
		panic("cannot poll headers only")
	}
	m := &ShardingBlockManager{
		logger: conf.ChainId.Logger().With().Str("scope", "dispatcher").Logger(),

		ws:          conf.Ws,
		c:           conf.C,
		dispatchers: make([]*logSubscriberDispatcher, max(conf.Shards, 1)),
		headerChan:  make(chan *types.Header),
		logChan:     make(chan types.Log),
		errChan:     make(chan error),

		pollingInterval: max(conf.PollingInterval, conf.ChainId.BlockSpeed()),
		pollingHeaders:  conf.PollingHeaders,
		pollingCapacity: 1000, // TODO config capacity
		subscribed:      set.NewSyncMapSet[common.Address](),
		blockSpeed:      conf.ChainId.BlockSpeed(),
	}
	for i := range m.dispatchers {
		m.dispatchers[i] = m.initDispatcher()
	}
	go m.dispatch()
	go func() {
		// eagerly load the latest block header
		ctx, cancel := config.RpcContext()
		defer cancel()
		if header, err := m.c.HeaderByNumber(ctx, nil); err == nil {
			m.header.CompareAndSwap(nil, header)
		}
	}()
	return m
}

func (m *ShardingBlockManager) LatestBlockNumber() uint64 {
	if m.header.Load() == nil {
		return 0
	}
	return m.header.Load().Number.Uint64()
}

func (m *ShardingBlockManager) ActiveBlockHeader() *types.Header {
	return m.header.Load()
}

func (m *ShardingBlockManager) SubscribeToLogs(subscriber LogSubscriber, addresses []common.Address, blockNumber uint64) error {
	for _, address := range addresses {
		var sf ShardingFunc
		cls, ok := subscriber.(ConfigurableLogSubscriber)
		if ok {
			sf = cls.Config().ShardingFunc
			if sf != nil {
				m.shardingFuncs.Store(address, sf)
			}
			// register related notifications
			if len(cls.Config().Transfers) > 0 {
				m.registerTransfers(address, cls.Config().Transfers)
			}
			if len(cls.Config().Collaterals) > 0 {
				m.registerCollaterals(address, cls.Config().Collaterals)
			}
		}
		if sf == nil {
			sf = func() int { return int(address.Big().Int64()) }
		}
		m.subscribed.Add(address)
		if err := m.getDispatcher(sf).subscribeToLogs(subscriber, address, blockNumber); err != nil {
			return err
		}
	}
	return nil
}

func (m *ShardingBlockManager) GetSubscriber(address common.Address) LogSubscriber {
	return m.getDispatcher(func() int { return int(address.Big().Int64()) }).getSubscriber(address)
}

func (m *ShardingBlockManager) GetSubscriberFunc(address common.Address, shardingFunc ShardingFunc) LogSubscriber {
	return m.getDispatcher(shardingFunc).getSubscriber(address)
}

func (m *ShardingBlockManager) Subscribe() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				m.logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else {
				m.logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				m.Subscribe()
			}()
		}
	}()

	if m.pollingHeaders {
		m.poller.Do(func() {
			go m.pollHeaders()
			go m.pollLogs()
		})
		return
	}

	ctx, cancel := config.RpcContext()
	defer cancel()
	headerSub, err := m.ws.SubscribeNewHead(ctx, m.headerChan)
	if err != nil {
		return
	}
	headerErr := headerSub.Err()

	logErr := headerErr
	var logSub ethereum.Subscription
	if m.pollingInterval == 0 {
		logSub, err = m.ws.SubscribeFilterLogs(ctx, ethereum.FilterQuery{}, m.logChan)
		if err != nil {
			headerSub.Unsubscribe()
			return
		}
		logErr = logSub.Err()
	} else {
		m.poller.Do(func() {
			go m.pollLogs()
		})
	}

	go func() {
		select {
		case err := <-headerErr:
			m.errChan <- err
		case err := <-logErr:
			m.errChan <- err
		}
	}()
	return
}

func (m *ShardingBlockManager) Deliver(logs []types.Log, headers []*types.Header) {
	for _, log := range logs {
		m.logChan <- log
	}
	for _, header := range headers {
		m.headerChan <- header
	}
}

func (m *ShardingBlockManager) Subscribed() []common.Address {
	result := make([]common.Address, 0, m.subscribed.Size())
	m.subscribed.Range(func(address common.Address) bool {
		result = append(result, address)
		return true
	})
	return result
}

func (m *ShardingBlockManager) pollHeaders() {
	// TODO tuning polling header logic
	f := func() (*types.Header, error) {
		ctx, cancel := config.RpcContext()
		defer cancel()
		return m.c.HeaderByNumber(ctx, nil)
	}

	last := m.header.Load()
	for {
		if h, err := f(); err == nil {
			if last != nil {
				// mock headers
				for bn := last.Number.Uint64() + 1; bn < h.Number.Uint64(); bn++ {
					m.headerChan <- &types.Header{
						Number: new(big.Int).SetUint64(bn),
						Time:   min(last.Time+uint64(m.blockSpeed/time.Second)*(bn-last.Number.Uint64()), h.Time),
					}
				}
			}
			last = h
			m.headerChan <- h
		} else {
			m.logger.Error().Err(err).Msg("failed to fetch latest header")
		}

		<-time.NewTimer(m.pollingInterval / 3).C
	}
}

func blockNumber(c *ethclient.Client) (uint64, error) {
	ctx, cancel := config.RpcContext()
	defer cancel()
	return c.BlockNumber(ctx)
}

func filterLogs(c *ethclient.Client, subscriber []common.Address, from, to uint64) ([]types.Log, error) {
	query := ethereum.FilterQuery{
		Addresses: subscriber,
		FromBlock: new(big.Int).SetUint64(from),
		ToBlock:   new(big.Int).SetUint64(to),
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	return c.FilterLogs(ctx, query)
}

func appendSubscribers(subscribers [][]common.Address, capacity int, addresses ...common.Address) [][]common.Address {
	if len(subscribers) == 0 {
		subscribers = append(subscribers, make([]common.Address, 0, capacity))
	}
	for _, address := range addresses {
		i := len(subscribers) - 1
		subscribers[i] = append(subscribers[i], address)
		if len(subscribers[i]) == capacity {
			subscribers = append(subscribers, make([]common.Address, 0, capacity))
		}
	}
	return subscribers
}

// marker for a complete log polling operation
var (
	period          = &subscriberLog{}
	errBlockLatency = errors.New("block latency")
)

func (m *ShardingBlockManager) pollLogs() {
	var from, to, failures uint64
	var err error
	filter := set.NewMapSet[common.Address]()
	subscribers := make([][]common.Address, 0)

Infinite:
	for {
		if err != nil {
			time.Sleep(time.Second)
			err = nil
		}

		if failures > 30 { // TODO configurable threshold
			for _, d := range m.dispatchers {
				d.logChan <- nil // send nil value to notify dispatchers for gap error
			}
			from = to - 1
			failures = 0
			m.logger.Warn().Uint64("block", from).Msg("reset log polling block")
		}

		if from == 0 {
			if h := m.header.Load(); h != nil {
				from = h.Number.Uint64()
			} else if from, err = blockNumber(m.c); err != nil {
				m.logger.Error().Err(err).Msg("failed to fetch block number")
				continue
			}
		}

		if m.subscribed.Size() > filter.Size() {
			size := m.subscribed.Size()
			m.logger.Debug().Int("subscribed", size).Int("filtered", filter.Size()).Msg("filling the filter")
			addresses := make([]common.Address, 0, size-filter.Size())
			m.subscribed.Range(func(address common.Address) bool {
				if filter.Add(address) {
					addresses = append(addresses, address)
				}
				return filter.Size() < size
			})
			subscribers = appendSubscribers(subscribers, m.pollingCapacity, addresses...)
		}

		if len(subscribers) > 0 {
			// if h := m.header.Load(); h != nil {
			// 	to = h.Number.Uint64()
			// 	d := time.Since(time.Unix(int64(h.Time), 0))
			// 	if d < 3*time.Second {
			// 		to = to - max(uint64(3*time.Second/m.blockSpeed), 1)
			// 	}
			// } else if to, err = blockNumber(m.c); err != nil {
			// 	m.logger.Error().Err(err).Msg("failed to fetch block number")
			// 	continue
			// }
			if to, err = blockNumber(m.c); err != nil {
				m.logger.Error().Err(err).Msg("failed to fetch block number")
				continue
			} else if to < from {
				err = errBlockLatency
				m.logger.Warn().Uint64("from", from).Uint64("to", to).Err(err).Send()
				continue
			}

			m.logger.Debug().Uint64("from", from).Uint64("to", to).Msg("polling logs")
			logs := make([][]types.Log, len(subscribers))
			// for i, subscriber := range subscribers {
			// 	if logs[i], err = filterLogs(m.c, subscriber, from, to); err != nil {
			// 		m.logger.Error().Uint64("from", from).Uint64("to", to).Int("capacity", len(subscriber)).Err(err).Msg("failed to fetch logs")
			// 		failures++
			// 		continue Infinite
			// 	}
			// }

			batch := make(chan chan any, len(subscribers))
			go func() {
				defer close(batch)
				for _, subscriber := range subscribers {
					ch := make(chan any, 1)
					go func() {
						defer close(ch)
						if logs, err := filterLogs(m.c, subscriber, from, to); err != nil {
							ch <- err
						} else {
							ch <- logs
						}
					}()
					batch <- ch
				}
			}()
			var i int
			for ch := range batch {
				v := <-ch
				if err, ok := v.(error); ok {
					m.logger.Error().Uint64("from", from).Uint64("to", to).Int("capacity", len(subscribers[i])).Err(err).Msg("failed to fetch logs")
					failures++
					continue Infinite
				}
				logs[i] = v.([]types.Log)
				i++
			}

			// the order of logs is critical!!!
			lgs := slices.Flat(logs)
			goslices.SortStableFunc(lgs, func(a, b types.Log) int {
				if a.BlockNumber == b.BlockNumber {
					return cmp.Compare(a.Index, b.Index)
				}
				return cmp.Compare(a.BlockNumber, b.BlockNumber)
			})
			for i := range lgs {
				m.dispatchLog(&lgs[i])
			}
			// dispatch the period log
			m.dispatchLog(nil)

			from = to + 1
			failures = 0
		}

		<-time.NewTimer(m.pollingInterval).C
	}
}

func (m *ShardingBlockManager) dispatch() {
	headerBuf := list.New() // if header gap occurred, push skipped headers into this buffer
	headersChan := make(chan []*types.Header)
	headerGapped := false

	for {
		select {
		case header := <-m.headerChan:
			m.logger.Debug().Uint64("block", header.Number.Uint64()).Time("time", time.Unix(int64(header.Time), 0)).Msg("block header received")
			if headerGapped {
				// TODO limit the buffer length
				headerBuf.PushBack(header)
				continue
			}
			gap := m.setHeader(header)
			if !m.pollingHeaders && gap > 1 {
				// header gap occured
				headerBuf.PushBack(header)
				if !headerGapped {
					from := m.header.Load().Number.Uint64() + 1
					to := header.Number.Uint64() - 1
					go m.fetchBlockHeaders(from, to, headersChan)
					headerGapped = true
				}
			}

		case headers := <-headersChan:
			headerGapped = false // clear the gap flag
			for _, header := range headers {
				m.header.Store(header)
				for _, d := range m.dispatchers {
					d.headerChan <- header
				}
			}
			for e := headerBuf.Front(); e != nil; e = headerBuf.Front() {
				header := headerBuf.Remove(e).(*types.Header)
				gap := m.setHeader(header)
				if !m.pollingHeaders && gap > 1 {
					headerBuf.PushFront(header) // restore the unstored header
					from := m.header.Load().Number.Uint64() + 1
					to := header.Number.Uint64() - 1
					go m.fetchBlockHeaders(from, to, headersChan)
					headerGapped = true
					break
				}
			}

		case log := <-m.logChan:
			m.logger.Trace().Uint64("block", log.BlockNumber).Uint("index", log.Index).Msg("received log")
			m.dispatchLog(&log)

		case err := <-m.errChan:
			if err == nil {
				// quit normally e.g unsubscribed
				return
			}
			m.logger.Error().Err(err).Msg("subscription failure")
			if m.pollingInterval == 0 {
				for _, d := range m.dispatchers {
					d.logChan <- nil // send nil value to notify dispatchers for subscription error
				}
			}
			go m.Subscribe()
		}
	}
}

func (m *ShardingBlockManager) initDispatcher() *logSubscriberDispatcher {
	d := &logSubscriberDispatcher{
		m:          m,
		subs:       make(map[common.Address]*subscription),
		headerChan: make(chan *types.Header, 1),
		subOpChan:  make(chan *subscribeOp),
		subReqChan: make(chan *subscriberReq),
		logChan:    make(chan *subscriberLog, 16),
	}
	go d.dispatch()
	return d
}

func (m *ShardingBlockManager) getDispatcher(shardingFunc ShardingFunc) *logSubscriberDispatcher {
	return m.dispatchers[shardingFunc()%len(m.dispatchers)]
}

func (m *ShardingBlockManager) registerTransfers(address common.Address, transfers []token.Token) {
	for _, transfer := range transfers {
		if transfer.Native() {
			continue
		}
		t := transfer.Address()
		value, ok := m.transfers.Load(t)
		if !ok {
			value, _ = m.transfers.LoadOrStore(t, set.NewSyncMapSet[common.Address]())
			m.subscribed.Add(t)
		}
		value.(set.Set[common.Address]).Add(address)
	}
}

func (m *ShardingBlockManager) registerCollaterals(address common.Address, collaterals []common.Address) {
	for _, c := range collaterals {
		value, ok := m.collaterals.Load(c)
		if !ok {
			value, _ = m.collaterals.LoadOrStore(c, set.NewSyncMapSet[common.Address]())
			m.subscribed.Add(c)
		}
		value.(set.Set[common.Address]).Add(address)
	}
}

func (m *ShardingBlockManager) dispatchLog(log *types.Log) {
	if log == nil {
		for _, d := range m.dispatchers {
			d.logChan <- period
		}
		return
	}

	addresses := set.NewMapSet[common.Address]()
	addresses.Add(log.Address)
	if value, ok := m.transfers.Load(log.Address); ok {
		if ok, from, to := UnpackTokenTransfer(log); ok {
			transfers := value.(set.Set[common.Address])
			if transfers.Has(from) {
				addresses.Add(from)
			}
			if transfers.Has(to) {
				addresses.Add(to)
			}
		}
	}
	if value, ok := m.collaterals.Load(log.Address); ok {
		collaterals := value.(set.Set[common.Address])
		collaterals.Range(func(c common.Address) bool {
			addresses.Add(c)
			return true
		})
	}
	addresses.Range(func(address common.Address) bool {
		d := m.getDispatcher(m.getShardingFunc(address))
		d.logChan <- &subscriberLog{address: address, raw: log}
		return true
	})
}

func (m *ShardingBlockManager) getShardingFunc(address common.Address) ShardingFunc {
	var sf ShardingFunc
	if cached, ok := m.shardingFuncs.Load(address); ok {
		sf = cached.(ShardingFunc)
	} else {
		sf = func() int { return int(address.Big().Int64()) }
	}
	return sf
}

func (m *ShardingBlockManager) fetchBlockHeaders(from uint64, to uint64, ch chan []*types.Header) ([]*types.Header, error) {
	headers := make([]*types.Header, 0, to-from+1)
	defer func() {
		if ch != nil {
			ch <- headers
		}
	}()

	for height := from; height <= to; height++ {
		header, err := m.c.HeaderByNumber(context.Background(), new(big.Int).SetUint64(height))
		if err != nil {
			m.logger.Error().Uint64("from", from).Uint64("to", to).Err(err).Msg("failed to fetch block headers")
			return headers, err
		}
		headers = append(headers, header)
	}
	return headers, nil
}

func (m *ShardingBlockManager) setHeader(header *types.Header) uint64 {
	var gap uint64 = 1
	h := m.header.Load()
	if h != nil {
		gap = header.Number.Uint64() - h.Number.Uint64()
		if gap > header.Number.Uint64() {
			// overflow
			gap = 0
		}
	}
	if m.pollingHeaders || gap == 1 {
		m.header.Store(header)
		for _, d := range m.dispatchers {
			d.headerChan <- header
		}
	}
	return gap
}

var (
	ErrDuplicateSubscriber = goerrors.New("duplicate subscriber")
	ErrOverdueSubscriber   = goerrors.New("overdue subscriber")
)

type logSubscriberDispatcher struct {
	m    *ShardingBlockManager
	subs map[common.Address]*subscription

	// for dispatch
	headerChan chan *types.Header
	subOpChan  chan *subscribeOp
	subReqChan chan *subscriberReq
	logChan    chan *subscriberLog // this channel will have multiple writers but only one reader
}

func (d *logSubscriberDispatcher) dispatch() {
	headers := NewHistory[*types.Header]()
	updated := set.NewMapSet[common.Address]()
	blockNumber := uint64(0)
	serialized := list.New()
	logs := list.New()

	for {
		select {
		case header := <-d.headerChan:
			headers.Append(header.Number.Uint64(), header)

		case op := <-d.subOpChan:
			sub, ok := d.subs[op.address]
			if ok {
				if sub.subscriber != op.subcriber {
					op.errChan <- ErrDuplicateSubscriber
				} else if sub.blockNumber > op.blockNumber {
					op.errChan <- ErrOverdueSubscriber
				}
				sub.blockNumber = op.blockNumber
				continue
			}

			sub = &subscription{
				subscriber:  op.subcriber,
				address:     op.address,
				blockNumber: op.blockNumber,
				logs:        make(map[uint64][]*types.Log),
			}
			if cls, ok := op.subcriber.(ConfigurableLogSubscriber); ok {
				sub.serialized = cls.Config().Serialized
				if sub.serialized {
					sub.logs = nil
				}
			}
			sub.subscriber.SetTracking(true)
			// after the subscription operation, eagerly deliver the already received logs
			for e := logs.Front(); e != nil; e = e.Next() {
				log := e.Value.(*subscriberLog)
				if log.address == op.address && sub.deliver(log.raw) {
					updated.Add(log.address)
					if sub.serialized {
						serialized.PushBack(log)
					}
				}
			}
			d.subs[op.address] = sub
			close(op.errChan)

		case req := <-d.subReqChan:
			sub := d.subs[req.address]
			if sub != nil {
				req.subChan <- sub.subscriber
			}
			close(req.subChan)

		case log := <-d.logChan:
			if log == nil {
				// nil log indicates subscription error, clear all buffers and invaliate all subscribers
				updated.Clear()
				blockNumber = 0
				serialized.Init()
				logs.Init()
				for _, s := range d.subs {
					s.invalidate()
				}
				continue
			} else if log == period {
				blockNumber++
				d.flush(blockNumber-1, headers, updated, serialized, logs)
				continue
			}
			if log.raw.Removed {
				continue
			}

			if log.raw.BlockNumber > blockNumber {
				blockNumber = log.raw.BlockNumber
				d.flush(blockNumber-1, headers, updated, serialized, logs)
			}

			logs.PushBack(log)
			if sub, ok := d.subs[log.address]; ok && sub.deliver(log.raw) {
				updated.Add(log.address)
				if sub.serialized {
					serialized.PushBack(log)
				}
			}
		}
	}
}

type subscriberLog struct {
	address common.Address
	raw     *types.Log
}

type subscribeOp struct {
	subcriber   LogSubscriber
	address     common.Address
	blockNumber uint64
	errChan     chan error
}

func (d *logSubscriberDispatcher) subscribeToLogs(subscriber LogSubscriber, address common.Address, blockNumber uint64) error {
	op := &subscribeOp{
		subcriber:   subscriber,
		address:     address,
		blockNumber: blockNumber,
		errChan:     make(chan error, 1),
	}
	d.subOpChan <- op
	return <-op.errChan
}

type subscriberReq struct {
	address common.Address
	subChan chan LogSubscriber
}

func (d *logSubscriberDispatcher) getSubscriber(address common.Address) LogSubscriber {
	req := &subscriberReq{address: address, subChan: make(chan LogSubscriber, 1)}
	d.subReqChan <- req
	return <-req.subChan
}

func (d *logSubscriberDispatcher) flush(blockNumber uint64, headers *Histroy[*types.Header], updated set.Set[common.Address], serialized, logs *list.List) {
	first, _ := headers.First()
	last, _ := headers.Last()
	if last > blockNumber {
		last = blockNumber
	}
	if first > last {
		return
	}
	d.m.logger.Debug().Uint64("from", first).Uint64("to", last).Msg("flushing logs")

	subs := make(map[common.Address]*subscription)
	for address, sub := range d.subs {
		if sub.gapped(first) {
			sub.invalidate()
			sub.blockNumber = first
			updated.Remove(address)
			continue
		}
		if updated.Has(address) {
			if sub.serialized {
				subs[sub.address] = sub
			} else {
				sub.flush(headers, first, last)
			}
			if !sub.serialized && len(sub.logs) == 0 {
				updated.Remove(address)
			}
		} else if cls, ok := sub.subscriber.(ConfigurableLogSubscriber); !ok || cls.Config().PollingBlocks == 0 {
			// if the subscriber needs polling process, do not update the blockNumber
			sub.blockNumber = last
		}
	}
	flushSerialized(subs, serialized, headers, first, last)

	// TODO retain more logs and headers buffer
	for e := logs.Front(); e != nil; {
		log := e.Value.(*subscriberLog)
		if log.raw.BlockNumber >= first {
			break
		}
		remove := e
		e = e.Next()
		logs.Remove(remove)
	}
	headers.DeleteBefore(last, true)
}

type subscription struct {
	subscriber  LogSubscriber
	address     common.Address
	blockNumber uint64
	logs        map[uint64][]*types.Log
	serialized  bool
}

func (s *subscription) gapped(blockNumber uint64) bool {
	if s.blockNumber < s.subscriber.StateBlockNumber() {
		s.blockNumber = s.subscriber.StateBlockNumber()
	}
	if s.blockNumber == 0 || s.subscriber.Invalid() {
		return false
	}
	threshold := uint64(2)
	if cls, ok := s.subscriber.(ConfigurableLogSubscriber); ok && cls.Config().PollingBlocks > 0 {
		threshold = cls.Config().PollingBlocks
	}
	return s.blockNumber < blockNumber && blockNumber-s.blockNumber >= threshold
}

func (s *subscription) invalidate() {
	s.subscriber.Invalidate()
	if !s.serialized {
		clear(s.logs)
	}
}

func (s *subscription) deliver(log *types.Log) bool {
	if cls, ok := s.subscriber.(ConfigurableLogSubscriber); ok && cls.Config().PollingBlocks > 0 {
		return false
	}
	bn := log.BlockNumber
	if bn <= s.blockNumber {
		return false
	}
	if !s.serialized {
		logs := s.logs[bn]
		if goslices.ContainsFunc(logs, func(l *types.Log) bool { return l.Index == log.Index }) {
			// ignore duplicate log
			return false
		}
		s.logs[bn] = append(logs, log)
	}
	return true
}

func (s *subscription) flush(headers *Histroy[*types.Header], from uint64, to uint64) {
	logs := make([]*types.Log, 0)
	blockHeaders := make(map[uint64]*types.Header)
	for bn := from; bn <= to; bn++ {
		if v, ok := s.logs[bn]; ok && bn > s.blockNumber {
			logs = append(logs, v...)
			blockHeaders[bn], _ = headers.Get(bn)
		}
	}
	if err := s.subscriber.Update(logs, blockHeaders); err != nil || (s.blockNumber > 0 && s.blockNumber < from && from-s.blockNumber > 1) {
		if err == ErrSubscirberInvalid {
			// if the current subscriber is invalid, retain limited logs buffer
			for bn := range s.logs {
				if bn < from {
					delete(s.logs, bn)
				}
			}
			return
		}
		s.invalidate()
		return
	}
	s.blockNumber = to
	for bn := range s.logs {
		if bn <= to {
			delete(s.logs, bn)
		}
	}
}

func flushSerialized(subs map[common.Address]*subscription, serialized *list.List, headers *Histroy[*types.Header], from, to uint64) {
	blockHeaders := make(map[uint64]*types.Header)
	for e := serialized.Front(); e != nil; {
		log := e.Value.(*subscriberLog)
		bn := log.raw.BlockNumber
		if bn > to {
			break
		}
		if sub, ok := subs[log.address]; ok && sub.blockNumber < bn {
			blockHeaders[bn], _ = headers.Get(bn)
			if err := sub.subscriber.Update([]*types.Log{log.raw}, blockHeaders); err != nil || (sub.blockNumber > 0 && sub.blockNumber < from && from-sub.blockNumber > 1) {
				if err != ErrSubscirberInvalid {
					// if the current subscriber is invalid, no need to invalidate again
					sub.invalidate()
				}
				delete(subs, log.address)
			}
		}
		remove := e
		e = e.Next()
		serialized.Remove(remove)
	}
	for _, sub := range subs {
		sub.blockNumber = to
	}
}
