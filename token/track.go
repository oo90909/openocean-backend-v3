package token

import (
	"math/big"
	"sync"

	"backend.v3/state"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type TokenTracker struct {
	state.StatefulLogSubscriber[big.Int]

	abi      *abi.ABI
	balances sync.Map
}

func NewTokenTracer(bm state.BlockManager, address common.Address) *TokenTracker {
	tt := &TokenTracker{}
	tt.EnsureStatefulLogSubscriber(bm, []common.Address{address}, tt.processLog)
	return tt
}

func NewTokenTrackerWithSupply(bm state.BlockManager, address common.Address, supply *big.Int, blockNumber uint64) (*TokenTracker, error) {
	tt := NewTokenTracer(bm, address)
	tt.SetState(supply, blockNumber)
	return tt, tt.Initialize(blockNumber, state.StatefulInitialization[big.Int]{State: supply, Nillable: true})
}

func (tt *TokenTracker) processLog(s *big.Int, log *types.Log, header *types.Header) (*big.Int, error) {
	return nil, nil
}
