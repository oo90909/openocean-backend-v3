package multicall

import (
	"context"
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/multicall2"
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rs/zerolog"
)

type Multicall struct {
	addr   common.Address
	c      *ethclient.Client
	cs     []*ethclient.Client
	abi    *abi.ABI
	Logger zerolog.Logger
}

type Result struct {
	Success    bool `json:"success"`
	ReturnData any  `json:"returnData"`
}

func (r *Result) Data() any {
	return r.ReturnData.([]any)[0]
}

func NewMulticall(chainId chain.ChainId, address common.Address, client *ethclient.Client) *Multicall {
	return NewMulticallWithCollaborators(chainId, address, client, nil)
}

func NewMulticallWithCollaborators(chainId chain.ChainId, address common.Address, client *ethclient.Client, collaborators []*ethclient.Client) *Multicall {
	return &Multicall{
		addr:   address,
		c:      client,
		cs:     collaborators,
		abi:    abis.Get(multicall2.Multicall2ABI),
		Logger: chainId.Logger(),
	}
}

func (m *Multicall) Aggregate(ctx context.Context, calls ...*ContractCall) (uint64, []any, error) {
	return m.aggregate(ctx, nil, calls...)
}

func (m *Multicall) AggregateWithBlock(ctx context.Context, blockNumber uint64, calls ...*ContractCall) (uint64, []any, error) {
	return m.aggregate(ctx, new(big.Int).SetUint64(blockNumber), calls...)
}

func (m *Multicall) client() *ethclient.Client {
	return m.c
}

func (m *Multicall) aggregate(ctx context.Context, bn *big.Int, calls ...*ContractCall) (blockNumber uint64, results []any, err error) {
	if len(calls) == 0 {
		return 0, []any{}, nil
	}
	aggregateCalls := make([]multicall2.Multicall2Call, len(calls))
	for i, call := range calls {
		aggregateCalls[i] = call.mutlicall()
	}

	calldata, err := m.abi.Pack("aggregate", aggregateCalls)
	if err != nil {
		panic(err)
	}
	res, err := m.client().CallContract(ctx, ethereum.CallMsg{To: &m.addr, Data: calldata}, bn)
	if err != nil {
		return 0, nil, err
	}
	unpacked, err := m.abi.Unpack("aggregate", res)
	if err != nil {
		return 0, nil, err
	}

	blockNumber = unpacked[0].(*big.Int).Uint64()
	results = make([]any, len(calls))
	for i, resp := range unpacked[1].([][]byte) {
		result, err := calls[i].method.Outputs.Unpack(resp)
		if err != nil {
			return blockNumber, results, err
		}
		if len(result) == 1 {
			results[i] = result[0] // flatten if only one field returned
		} else {
			results[i] = result
		}
	}
	return
}

func (m *Multicall) TryAggregate(ctx context.Context, calls ...*ContractCall) (results []Result, err error) {
	return m.tryAggregate(ctx, nil, calls...)
}

func (m *Multicall) TryAggregateWithBlock(ctx context.Context, blockNumber uint64, calls ...*ContractCall) (results []Result, err error) {
	return m.tryAggregate(ctx, new(big.Int).SetUint64(blockNumber), calls...)
}

func (m *Multicall) tryAggregate(ctx context.Context, bn *big.Int, calls ...*ContractCall) (results []Result, err error) {
	if len(calls) == 0 {
		return []Result{}, nil
	}
	aggregateCalls := make([]multicall2.Multicall2Call, len(calls))
	for i, call := range calls {
		aggregateCalls[i] = call.mutlicall()
	}

	calldata, err := m.abi.Pack("tryAggregate", false, aggregateCalls)
	if err != nil {
		panic(err)
	}
	res, err := m.client().CallContract(ctx, ethereum.CallMsg{To: &m.addr, Data: calldata}, bn)
	if err != nil {
		return nil, err
	}
	unpacked, err := m.abi.Unpack("tryAggregate", res)
	if err != nil {
		return nil, err
	}

	results = make([]Result, len(calls))
	for i, resp := range unpacked[0].([]struct {
		Success    bool    `json:"success"`
		ReturnData []uint8 `json:"returnData"`
	}) {
		var result Result
		result.Success = resp.Success
		result.ReturnData, _ = calls[i].method.Outputs.Unpack(resp.ReturnData)
		results[i] = result
	}
	return
}

func (m *Multicall) BlockNumber(ctx context.Context) (uint64, error) {
	return m.client().BlockNumber(ctx)
}

var multicallInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*Multicall, error) {
	return NewMulticallWithCollaborators(chainId, chainId.MulticallContract(), chainId.RpcClient(), chainId.CollaborateRpcClients()), nil
})

func MulticallOfChain(chainId chain.ChainId) *Multicall {
	return multicallInstances.InstanceOf(chainId)
}
