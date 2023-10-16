package state

import (
	"cmp"
	"container/list"
	"context"
	"fmt"
	"math/big"
	"sync/atomic"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"golang.org/x/exp/slices"
)

type DispatchBlockManager struct {
	c           *ethclient.Client
	dispatchers []*logSubscriberDispatcher
	capacity    *big.Int
	header      atomic.Pointer[types.Header]

	// for dispatch
	headerChan chan *types.Header
	errChan    chan error
}

func NewDispatchBlockManager(client *ethclient.Client) *DispatchBlockManager {
	return NewDispatchBlockManagerWithCapacity(client, 1)
}

func NewDispatchBlockManagerWithCapacity(client *ethclient.Client, capacity int64) *DispatchBlockManager {
	m := &DispatchBlockManager{
		c:           client,
		dispatchers: make([]*logSubscriberDispatcher, capacity),
		capacity:    big.NewInt(capacity),
		headerChan:  make(chan *types.Header),
		errChan:     make(chan error),
	}
	for i := range m.dispatchers {
		m.dispatchers[i] = initDispatcher(m.c)
	}
	go m.dispatch()
	return m
}

func (m *DispatchBlockManager) LatestBlockNumber() uint64 {
	if m.header.Load() == nil {
		return 0
	}
	return m.header.Load().Number.Uint64()
}

func (m *DispatchBlockManager) ActiveBlockHeader() *types.Header {
	return m.header.Load()
}

func (m *DispatchBlockManager) SubscribeToLogs(subscriber LogSubscriber, address common.Address, blockNumber uint64) (LogSubscriber, error) {
	return m.getDispatcher(address).subscribeToLogs(subscriber, address, blockNumber)
}

func (m *DispatchBlockManager) GetSubscriber(address common.Address) LogSubscriber {
	return nil
}

func (m *DispatchBlockManager) SubscribeHeader(ctx context.Context) error {
	sub, err := m.c.SubscribeNewHead(ctx, m.headerChan)
	if err != nil {
		return err
	}
	go func() {
		err := <-sub.Err()
		m.errChan <- err
	}()
	return nil
}

func (m *DispatchBlockManager) dispatch() {
	headerBuf := list.New() // if header gap occurred, push skipped headers into this buffer
	headersChan := make(chan []*types.Header)
	gapped := false

	for {
		select {
		case header := <-m.headerChan:
			if gapped {
				// TODO limit the buffer length
				headerBuf.PushBack(header)
				continue
			}
			gap := m.setHeader(header)
			if gap > 1 {
				// header gap occured
				headerBuf.PushBack(header)
				if !gapped {
					from := m.header.Load().Number.Uint64() + 1
					to := header.Number.Uint64() - 1
					go m.fetchBlockHeaders(from, to, headersChan)
					gapped = true
				}
			}

		case headers := <-headersChan:
			gapped = false // clear the gap flag
			for _, header := range headers {
				m.header.Store(header)
				for _, d := range m.dispatchers {
					d.headerChan <- header
				}
			}
			for e := headerBuf.Front(); e != nil; e = headerBuf.Front() {
				header := headerBuf.Remove(e).(*types.Header)
				gap := m.setHeader(header)
				if gap > 1 {
					headerBuf.PushFront(header) // restore the unstored header
					from := m.header.Load().Number.Uint64() + 1
					to := header.Number.Uint64() - 1
					go m.fetchBlockHeaders(from, to, headersChan)
					gapped = true
					continue
				}
			}

		case err := <-m.errChan:
			if err == nil {
				// quit normally e.g unsubscribed
				return
			}
			fmt.Println(err) // TODO log error
			err = m.SubscribeHeader(context.Background())
			if err != nil {
				// TODO reschedule
				panic(err)
			}
		}
	}
}

func (m *DispatchBlockManager) getDispatcher(address common.Address) *logSubscriberDispatcher {
	mod := address.Big()
	mod = mod.Mod(mod, m.capacity)
	return m.dispatchers[mod.Int64()]
}

func (m *DispatchBlockManager) fetchBlockHeaders(from uint64, to uint64, ch chan []*types.Header) ([]*types.Header, error) {
	blockNumbers := make([]*types.Header, to-from+1)
	defer func() {
		if ch != nil {
			ch <- blockNumbers
		}
	}()

	for height := from; height <= to; height++ {
		header, err := m.c.HeaderByNumber(context.Background(), new(big.Int).SetUint64(height))
		if err != nil {
			// TODO logging error
			return blockNumbers, err
		}
		blockNumbers[height-from] = header
	}
	return blockNumbers, nil
}

func (m *DispatchBlockManager) setHeader(header *types.Header) uint64 {
	var gap uint64 = 1
	h := m.header.Load()
	if h != nil {
		gap = header.Number.Uint64() - h.Number.Uint64()
		if gap > header.Number.Uint64() {
			// overflow
			gap = 0
		}
	}
	if gap == 1 {
		m.header.Store(header)
		for _, d := range m.dispatchers {
			d.headerChan <- header
		}
	}
	return gap
}

type logSubscriberDispatcher struct {
	c    *ethclient.Client
	subs map[string]*subscription

	// for dispatch
	headerChan chan *types.Header
	subOpChan  chan *subscribeOp
	subReqChan chan *subscriberReq
	logChan    chan types.Log // this channel will have multiple writers but only one reader
}

func initDispatcher(client *ethclient.Client) *logSubscriberDispatcher {
	d := &logSubscriberDispatcher{
		c:          client,
		subs:       make(map[string]*subscription),
		headerChan: make(chan *types.Header, 1),
		subOpChan:  make(chan *subscribeOp),
		subReqChan: make(chan *subscriberReq),
		logChan:    make(chan types.Log),
	}
	go d.dispatch()
	return d
}

func (d *logSubscriberDispatcher) dispatch() {
	headers := make([]*types.Header, 0)

	for {
		select {
		case header := <-d.headerChan:
			fmt.Println(header.Number.Uint64())
			headers = append(headers, header)

		case op := <-d.subOpChan:
			exist, ok := d.subs[op.address]
			if ok {
				op.subChan <- exist.subscriber
				continue
			}
			query := ethereum.FilterQuery{
				Addresses: []common.Address{common.HexToAddress(op.address)},
				FromBlock: new(big.Int).SetUint64(op.blockNumber),
			}
			sub, err := d.c.SubscribeFilterLogs(context.Background(), query, d.logChan) // TODO
			if err != nil {
				op.errChan <- err
				continue
			}
			dsub := &subscription{
				subscriber: op.subcriber,
				address:    op.address,
				logs:       make([]types.Log, 0),
				errChan:    sub.Err(),
			}
			dsub.blockNumber.Store(op.blockNumber)
			d.subs[op.address] = dsub
			go dsub.handleError(d.c, d.logChan)

		case log := <-d.logChan:
			address := log.Address.String()
			sub, ok := d.subs[address]
			if !ok {
				// panic?
				continue
			}
			blockNumber := sub.blockNumber.Load()
			if blockNumber == log.BlockNumber {
				sub.logs = append(sub.logs, log)
			} else if blockNumber > log.BlockNumber {
				sub.flush(headers)
			}
		}
	}
}

type subscribeOp struct {
	subcriber   LogSubscriber
	address     string
	blockNumber uint64
	subChan     chan LogSubscriber
	errChan     chan error
}

func (d *logSubscriberDispatcher) subscribeToLogs(subscriber LogSubscriber, address common.Address, blockNumber uint64) (LogSubscriber, error) {
	op := &subscribeOp{
		subcriber:   subscriber,
		address:     address.String(),
		blockNumber: blockNumber,
		subChan:     make(chan LogSubscriber, 1),
		errChan:     make(chan error, 1),
	}
	d.subOpChan <- op
	select {
	case sub := <-op.subChan:
		return sub, nil
	case err := <-op.errChan:
		return nil, err
	}
}

type subscription struct {
	subscriber  LogSubscriber
	address     string
	blockNumber atomic.Uint64
	logs        []types.Log
	errChan     <-chan error
}

func (s *subscription) handleError(client *ethclient.Client, ch chan<- types.Log) {
	for {
		err := <-s.errChan
		if err == nil {
			break
		}
		query := ethereum.FilterQuery{
			Addresses: []common.Address{common.HexToAddress(s.address)},
			FromBlock: new(big.Int).SetUint64(s.blockNumber.Load()),
		}
		sub, err := client.SubscribeFilterLogs(context.Background(), query, ch) // TODO
		if err != nil {
			// TODO reschedule?
			break
		}
		s.errChan = sub.Err()
	}
}

func (s *subscription) flush(headers []*types.Header) {
	if len(s.logs) != 0 {
		idx, ok := slices.BinarySearchFunc(headers, s.blockNumber.Load(), func(h *types.Header, bn uint64) int {
			return cmp.Compare(h.Nonce.Uint64(), bn)
		})
		if ok {
			header := headers[idx]
			blockNumber := header.Number.Uint64()
			s.subscriber.Update(s.logs, map[uint64]*types.Header{blockNumber: header})
		}
	}
}

type subscriberReq struct {
	address string
	subChan chan LogSubscriber
}
