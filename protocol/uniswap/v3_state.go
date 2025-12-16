package uniswap

import (
	"math/big"

	"backend.v3/abis/generated/uniswap"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/state"
	"github.com/ethereum/go-ethereum/common"
)

type uniswapV3State struct {
	Pool        *entities.PoolState `json:"pool"`
	Balance0    *big.Int            `json:"b0"`
	Balance1    *big.Int            `json:"b1"`
	BitmapRange int32               `json:"br"`
	Fee         uint64              `json:"fee"`
}

func (s *uniswapV3State) onMint(event *uniswap.UniswapV3PoolMint) (*uniswapV3State, error) {
	tickLower := event.TickLower.Int64()
	tickUpper := event.TickUpper.Int64()
	liquidityDelta := event.Amount
	pool, err := s.Pool.ModifyPosition(int(tickLower), int(tickUpper), liquidityDelta)
	if err != nil {
		return nil, err
	}
	return &uniswapV3State{
		Pool:        pool,
		Balance0:    new(big.Int).Add(s.Balance0, event.Amount0),
		Balance1:    new(big.Int).Add(s.Balance1, event.Amount1),
		BitmapRange: s.BitmapRange,
		Fee:         s.Fee,
	}, nil
}

func (s *uniswapV3State) onBurn(event *uniswap.UniswapV3PoolBurn) (*uniswapV3State, error) {
	tickLower := event.TickLower.Int64()
	tickUpper := event.TickUpper.Int64()
	liquidityDelta := new(big.Int).Neg(event.Amount)
	pool, err := s.Pool.ModifyPosition(int(tickLower), int(tickUpper), liquidityDelta)
	if err != nil {
		return nil, err
	}
	return &uniswapV3State{
		Pool:        pool,
		Balance0:    s.Balance0,
		Balance1:    s.Balance1,
		BitmapRange: s.BitmapRange,
		Fee:         s.Fee,
	}, nil
}

func (s *uniswapV3State) onFlash(event *uniswap.UniswapV3PoolFlash) (*uniswapV3State, error) {
	return &uniswapV3State{
		Pool:        s.Pool,
		Balance0:    new(big.Int).Add(s.Balance0, event.Paid0),
		Balance1:    new(big.Int).Add(s.Balance1, event.Paid1),
		BitmapRange: s.BitmapRange,
		Fee:         s.Fee,
	}, nil
}

func (s *uniswapV3State) onCollect(event *uniswap.UniswapV3PoolCollect) (*uniswapV3State, error) {
	return &uniswapV3State{
		Pool:        s.Pool,
		Balance0:    new(big.Int).Sub(s.Balance0, event.Amount0),
		Balance1:    new(big.Int).Sub(s.Balance1, event.Amount1),
		BitmapRange: s.BitmapRange,
		Fee:         s.Fee,
	}, nil
}

func (s *uniswapV3State) onCollectProtocol(event *uniswap.UniswapV3PoolCollectProtocol) (*uniswapV3State, error) {
	return &uniswapV3State{
		Pool:        s.Pool,
		Balance0:    new(big.Int).Sub(s.Balance0, event.Amount0),
		Balance1:    new(big.Int).Sub(s.Balance1, event.Amount1),
		BitmapRange: s.BitmapRange,
		Fee:         s.Fee,
	}, nil
}

func (s *uniswapV3State) onSwap(event *uniswap.UniswapV3PoolSwap) (*uniswapV3State, error) {
	amount0 := event.Amount0
	amount1 := event.Amount1
	if amount0.Sign() < 0 && amount1.Sign() < 0 { // could be possible?
		return nil, state.ErrInvalidLogReceived
	}
	pool, err := s.Pool.Swap(event.SqrtPriceX96, event.Tick, event.Liquidity)
	if err != nil {
		return nil, err
	}
	return &uniswapV3State{
		Pool:        pool,
		Balance0:    new(big.Int).Add(s.Balance0, amount0),
		Balance1:    new(big.Int).Add(s.Balance1, amount1),
		BitmapRange: s.BitmapRange,
		Fee:         s.Fee,
	}, nil
}

func (s *uniswapV3State) onSwap0(event *uniswap.UniswapV3PoolSwap0) (*uniswapV3State, error) {
	amount0 := event.Amount0
	amount1 := event.Amount1
	if amount0.Sign() < 0 && amount1.Sign() < 0 { // could be possible?
		return nil, state.ErrInvalidLogReceived
	}
	pool, err := s.Pool.Swap(event.SqrtPriceX96, event.Tick, event.Liquidity)
	if err != nil {
		return nil, err
	}
	return &uniswapV3State{
		Pool:        pool,
		Balance0:    new(big.Int).Add(s.Balance0, amount0),
		Balance1:    new(big.Int).Add(s.Balance1, amount1),
		BitmapRange: s.BitmapRange,
		Fee:         s.Fee,
	}, nil
}

type ExactInputSingleParams struct {
	TokenIn           common.Address
	TokenOut          common.Address
	TickSpacing       *big.Int
	Recipient         common.Address
	Deadline          *big.Int
	AmountIn          *big.Int
	AmountOutMinimum  *big.Int
	SqrtPriceLimitX96 *big.Int
}
