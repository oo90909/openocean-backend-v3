package testsuite

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"testing"
	"time"

	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type ProtocolOutput struct {
	Ctx protocol.Context

	ProtocolId string
	From       token.Token
	To         token.Token
	Input      *big.Int

	Subscribe []common.Address
	CallMsg   ethereum.CallMsg
	Unpacker  func([]byte) (any, error)
}

func (po *ProtocolOutput) Verify(t *testing.T, startBlock, skipBlock uint64, wait time.Duration) error {
	ps := po.Ctx.FindProtocols(po.From, po.To, nil, nil)
	i := slices.IndexFunc(ps, func(p protocol.Protocol) bool { return p.Id() == po.ProtocolId })
	if i < 0 {
		return fmt.Errorf("protocol of id %s not found", po.ProtocolId)
	}
	p := ps[i]

	preflights := make([]state.MulticallStatePreflight, 0)
	awares := make([]state.MulticallStateAware, 0)
	for _, rp := range protocol.RealProtocols(p) {
		if preflight, ok := rp.(state.MulticallStatePreflight); ok {
			preflights = append(preflights, preflight)
		}
		if aware, ok := rp.(state.MulticallStateAware); ok {
			aware.InitializeState(nil, po.Ctx.LatestBlockNumber())
			awares = append(awares, aware)
		}
	}

	pf := state.NewMulticallPreflightFetcherWithBlock(multicall.MulticallOfChain(po.Ctx.ChainId()), startBlock, preflights...)
	err := pf.Fetch()
	if err != nil {
		return err
	}
	fetcher := state.NewMulticallStateFetcherWithBlock(multicall.MulticallOfChain(po.Ctx.ChainId()), startBlock, awares...)
	err = fetcher.Fetch()
	if err != nil {
		return err
	}
	c := p.Compute(po.From, po.To, startBlock, protocol.ComputeArguments{})
	if c == nil {
		return fmt.Errorf("cannot compute offchain output")
	}
	amount, _, _ := c(0, po.Input)
	t.Logf("offchain result on block %d is %s", startBlock, amount)

	rpc := po.Ctx.RpcClient()
	res, err := rpc.CallContract(context.Background(), po.CallMsg, new(big.Int).SetUint64(startBlock))
	if err != nil {
		return err
	}
	result, err := po.Unpacker(res)
	if err != nil {
		return err
	}
	t.Logf("onchain result on block %d is %v", startBlock, result)

	subscribed := append(po.Subscribe, po.Ctx.BlockManger().(*state.ShardingBlockManager).Subscribed()...)
	endBlock := startBlock + skipBlock
	logs := make([]types.Log, 0)
	for from := startBlock + 1; from < endBlock+1; {
		to := min(from+2000, endBlock)
		lgs, err := rpc.FilterLogs(context.Background(), ethereum.FilterQuery{
			Addresses: subscribed,
			FromBlock: new(big.Int).SetUint64(from),
			ToBlock:   new(big.Int).SetUint64(to),
		})
		if err != nil {
			return err
		}
		logs = append(logs, lgs...)
		from = to + 1
	}
	if lgs, err := rpc.FilterLogs(context.Background(), ethereum.FilterQuery{
		FromBlock: new(big.Int).SetUint64(endBlock + 1),
		ToBlock:   new(big.Int).SetUint64(endBlock + 1),
	}); err != nil {
		return err
	} else {
		logs = append(logs, lgs...)
	}

	headers := make([]*types.Header, 0)
	for j := startBlock + 1; j <= endBlock+1; j++ {
		// if header, err := rpc.HeaderByNumber(context.Background(), new(big.Int).SetUint64(j)); err == nil {
		// 	headers = append(headers, header)
		// } else {
		// 	return err
		// }
		headers = append(headers, &types.Header{Number: big.NewInt(int64(j))})
	}

	bm := po.Ctx.BlockManger().(*state.ShardingBlockManager)
	bm.Deliver(logs, headers)

	time.Sleep(wait)

	c = p.Compute(po.From, po.To, endBlock, protocol.ComputeArguments{})
	amount, _, _ = c(0, po.Input)
	t.Logf("offchain result on block %d is %s", endBlock, amount)

	res, err = rpc.CallContract(context.Background(), po.CallMsg, new(big.Int).SetUint64(endBlock))
	if err != nil {
		return err
	}
	result, err = po.Unpacker(res)
	if err != nil {
		return err
	}
	t.Logf("onchain result on block %d is %v", endBlock, result)

	return nil
}
