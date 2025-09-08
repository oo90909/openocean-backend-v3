package entities

import (
	"errors"
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/token"
	"github.com/KyberNetwork/int256"
	"github.com/holiman/uint256"
)

var (
	ErrSqrtPriceLimitX96TooLow  = errors.New("sqrtPriceLimitX96 too low")
	ErrSqrtPriceLimitX96TooHigh = errors.New("sqrtPriceLimitX96 too high")
	ErrTickNotFound             = errors.New("tick not found")
)

type StepComputations struct {
	sqrtPriceStartX96 *abis.Uint256
	tickNext          int
	initialized       bool
	sqrtPriceNextX96  *abis.Uint256
	amountIn          *abis.Uint256
	amountOut         *abis.Uint256
	feeAmount         *abis.Uint256
}

func (step *StepComputations) amountInAndFeeInt256() (*abis.Int256, error) {
	return solidity.ToInt256(new(abis.Uint256).Add(step.amountIn, step.feeAmount))
}

func (step *StepComputations) amountOutInt256() (*abis.Int256, error) {
	return solidity.ToInt256(step.amountOut)
}

type SwapState struct {
	amountRemaining  *abis.Int256
	amountCalculated *abis.Int256
	sqrtPriceX96     *abis.Uint256
	tick             int
	liquidity        *abis.Uint256
}

// Represents a V3 pool
type Pool struct {
	token0       token.Token
	token1       token.Token
	fee          uint64
	sqrtRatioX96 *abis.Uint256
	liquidity    *abis.Uint256
	tickCurrent  int
	tickSpacing  int
	ticks        UniswapTicks
	tickBitmap   UniswapTickBitmap
	flatTicks    bool
}

/**
 * Construct a pool
 * @param tokenA One of the tokens in the pool
 * @param tokenB The other token in the pool
 * @param fee The fee in hundredths of a bips of the input amount of every swap that is collected by the pool
 * @param sqrtRatioX96 The sqrt of the current ratio of amounts of token1 to token0
 * @param liquidity The current value of in range liquidity
 * @param tickCurrent The current tick of the pool
 * @param ticks The current state of the pool ticks or a data provider that can return tick data
 */
func NewPool(token0, token1 token.Token, fee uint64, sqrtRatioX96, liquidity *abis.Uint256, tickCurrent, tickSpacing int, ticks UniswapTicks, tickBitmap UniswapTickBitmap, flatTicks bool) *Pool {
	return &Pool{
		token0:       token0,
		token1:       token1,
		fee:          fee,
		sqrtRatioX96: sqrtRatioX96,
		liquidity:    liquidity,
		tickCurrent:  tickCurrent,
		tickSpacing:  tickSpacing,
		ticks:        ticks,
		tickBitmap:   tickBitmap,
		flatTicks:    flatTicks,
	}
}

func (p *Pool) SetFee(fee uint64) {
	p.fee = fee
}

/**
 * Given an input amount of a token, return the computed output amount, and a pool with state updated after the trade
 * @param inputAmount The input amount for which to quote the output amount
 * @param sqrtPriceLimitX96 The Q64.96 sqrt price limit
 * @returns The output amount and the pool with updated state
 */
func (p *Pool) GetOutputAmount(from token.Token, amount *big.Int, sqrtPriceLimitX96 *big.Int) (*big.Int, error) {
	if p.ticks.Empty() {
		return constants.BigZero, nil
	}
	zeroForOne := from.Equals(p.token0)
	state, err := p.swap(zeroForOne, int256.MustFromBig(amount), uint256.MustFromBig(sqrtPriceLimitX96))
	return state.amountCalculated.Neg(state.amountCalculated).ToBig(), err
}

/**
 * Executes a swap
 * @param zeroForOne Whether the amount in is token0 or token1
 * @param amountSpecified The amount of the swap, which implicitly configures the swap as exact input (positive), or exact output (negative)
 * @param sqrtPriceLimitX96 The Q64.96 sqrt price limit. If zero for one, the price cannot be less than this value after the swap. If one for zero, the price cannot be greater than this value after the swap
 * @returns amountCalculated
 * @returns sqrtRatioX96
 * @returns liquidity
 * @returns tickCurrent
 */
func (p *Pool) swap(zeroForOne bool, amountSpecified *abis.Int256, sqrtPriceLimitX96 *abis.Uint256) (state SwapState, err error) {
	state.amountRemaining = new(abis.Int256).Set(amountSpecified)
	state.amountCalculated = new(abis.Int256)

	if sqrtPriceLimitX96 == nil {
		if sqrtPriceLimitX96, err = p.ticks.SqrtPriceX96Limit(zeroForOne); err != nil {
			return
		}
	}

	if zeroForOne {
		if sqrtPriceLimitX96.Cmp(math.MinSqrtRatioU256) <= 0 {
			err = ErrSqrtPriceLimitX96TooLow
			return
		}
		if sqrtPriceLimitX96.Cmp(p.sqrtRatioX96) >= 0 {
			err = ErrSqrtPriceLimitX96TooHigh
			return
		}
	} else {
		if sqrtPriceLimitX96.Cmp(math.MaxSqrtRatioU256) >= 0 {
			err = ErrSqrtPriceLimitX96TooHigh
			return
		}
		if sqrtPriceLimitX96.Cmp(p.sqrtRatioX96) <= 0 {
			err = ErrSqrtPriceLimitX96TooLow
			return
		}
	}

	// keep track of swap state
	exactInput := amountSpecified.Sign() >= 0
	state.sqrtPriceX96 = new(abis.Uint256).Set(p.sqrtRatioX96)
	state.tick = p.tickCurrent
	state.liquidity = new(abis.Uint256).Set(p.liquidity)

	tickSpacing := p.tickSpacing
	if p.flatTicks {
		// use uncompressed tick
		tickSpacing = 1
	}

	var step StepComputations
	// start swap while loop
	for !state.amountRemaining.IsZero() && state.sqrtPriceX96.Cmp(sqrtPriceLimitX96) != 0 {
		step.sqrtPriceStartX96 = state.sqrtPriceX96

		// because each iteration of the while loop rounds, we can't optimize this code (relative to the smart contract)
		// by simply traversing to the next available tick, we instead need to exactly replicate
		// tickBitmap.nextInitializedTickWithinOneWord
		step.tickNext, step.initialized, err = p.tickBitmap.NextInitializedTickWithinOneWord(state.tick, tickSpacing, zeroForOne)
		if err != nil {
			return
		}

		if step.tickNext < math.MinTick {
			step.tickNext = math.MinTick
		} else if step.tickNext > math.MaxTick {
			step.tickNext = math.MaxTick
		}

		step.sqrtPriceNextX96, err = math.GetSqrtRatioAtTickU256(step.tickNext)
		if err != nil {
			return
		}
		var targetValue *abis.Uint256
		if zeroForOne {
			if step.sqrtPriceNextX96.Cmp(sqrtPriceLimitX96) < 0 {
				targetValue = sqrtPriceLimitX96
			} else {
				targetValue = step.sqrtPriceNextX96
			}
		} else {
			if step.sqrtPriceNextX96.Cmp(sqrtPriceLimitX96) > 0 {
				targetValue = sqrtPriceLimitX96
			} else {
				targetValue = step.sqrtPriceNextX96
			}
		}

		state.sqrtPriceX96, step.amountIn, step.amountOut, step.feeAmount, err = math.ComputeSwapStep(state.sqrtPriceX96, targetValue, state.liquidity, state.amountRemaining, p.fee)
		if err != nil {
			return
		}

		var amountIn, amountOut *abis.Int256
		amountIn, err = step.amountInAndFeeInt256()
		if err != nil {
			return
		}
		amountOut, err = step.amountOutInt256()
		if err != nil {
			return
		}

		if exactInput {
			state.amountRemaining = state.amountRemaining.Sub(state.amountRemaining, amountIn)
			state.amountCalculated = state.amountCalculated.Sub(state.amountCalculated, amountOut)
		} else {
			state.amountRemaining = state.amountRemaining.Add(state.amountRemaining, amountOut)
			state.amountCalculated = state.amountCalculated.Add(state.amountCalculated, amountIn)
		}

		if state.sqrtPriceX96.Cmp(step.sqrtPriceNextX96) == 0 {
			// if the tick is initialized, run the tick transition
			if step.initialized {
				liquidityNet, ok := p.ticks.GetTick(step.tickNext)
				if !ok {
					err = ErrTickNotFound
					return
				}
				// if we're moving leftward, we interpret liquidityNet as the opposite sign
				// safe because liquidityNet cannot be type(int128).min
				if zeroForOne {
					state.liquidity = state.liquidity.Sub(state.liquidity, liquidityNet)
				} else {
					state.liquidity = state.liquidity.Add(state.liquidity, liquidityNet)
				}
			}
			if zeroForOne {
				state.tick = step.tickNext - 1
			} else {
				state.tick = step.tickNext
			}
		} else if state.sqrtPriceX96.Cmp(step.sqrtPriceStartX96) != 0 {
			// recompute unless we're on a lower tick boundary (i.e. already transitioned ticks), and haven't moved
			state.tick, err = math.GetTickAtSqrtRatioU256(state.sqrtPriceX96)
			if err != nil {
				return
			}
		}
	}
	return
}
