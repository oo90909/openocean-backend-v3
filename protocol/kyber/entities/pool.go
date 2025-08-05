package entities

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/protocol/kyber/math"
	"backend.v3/protocol/uniswap/entities"
	umath "backend.v3/protocol/uniswap/math"
	"backend.v3/token"
)

type SwapState struct {
	baseL            *big.Int // the cached base pool liquidity without reinvestment liquidity
	reinvestL        *big.Int // the cached reinvestment liquidity
	amountCalculated *big.Int // the opposite amout of sourceQty
	sqrtP            *big.Int // current sqrt(price), multiplied by 2^96
	currentTick      int      // the tick associated with the current price
}

type StepComputations struct {
	nextTick   int      // the next initialized tick
	startSqrtP *big.Int // the start sqrt price before each iteration
	nextSqrtP  *big.Int // the price of nextTick
	amountIn   *big.Int
	amountOut  *big.Int // the opposite amout of sourceQty
	deltaL     *big.Int
}

type Pool struct {
	token0            token.Token
	token1            token.Token
	fee               uint64
	sqrtRatioX96      *big.Int
	liquidity         *big.Int
	reinvestLiquidity *big.Int
	currentTick       int
	ticks             Ticks
}

func NewPool(token0, token1 token.Token, fee uint64, sqrtRatioX96 *big.Int, liquidity, reinvestLiquidity *big.Int, tickCurrent int, ticks Ticks) *Pool {
	return &Pool{
		token0:            token0,
		token1:            token1,
		fee:               fee,
		sqrtRatioX96:      sqrtRatioX96,
		liquidity:         liquidity,
		reinvestLiquidity: reinvestLiquidity,
		currentTick:       tickCurrent,
		ticks:             ticks,
	}
}

func (p *Pool) GetOutputAmount(from token.Token, amount *big.Int, sqrtPriceLimitX96 *big.Int) (*big.Int, error) {
	if p.ticks.Empty() {
		return constants.BigZero, nil
	}
	zeroForOne := from.Equals(p.token0)
	state, err := p.swap(zeroForOne, amount, sqrtPriceLimitX96)
	if err != nil {
		return nil, err
	}
	return state.amountCalculated.Neg(state.amountCalculated), nil
}

func (p *Pool) swap(zeroForOne bool, amountSpecified, sqrtPriceLimitX96 *big.Int) (state SwapState, err error) {
	if sqrtPriceLimitX96 == nil {
		var price *abis.Uint256
		if price, err = p.ticks.SqrtPriceX96Limit(zeroForOne); err != nil {
			return
		}
		sqrtPriceLimitX96 = price.ToBig()
	}

	if zeroForOne {
		if sqrtPriceLimitX96.Cmp(umath.MinSqrtRatio) < 0 {
			err = entities.ErrSqrtPriceLimitX96TooLow
			return
		}
		if sqrtPriceLimitX96.Cmp(p.sqrtRatioX96) > 0 {
			err = entities.ErrSqrtPriceLimitX96TooHigh
			return
		}
	} else {
		if sqrtPriceLimitX96.Cmp(umath.MaxSqrtRatio) > 0 {
			err = entities.ErrSqrtPriceLimitX96TooHigh
			return
		}
		if sqrtPriceLimitX96.Cmp(p.sqrtRatioX96) < 0 {
			err = entities.ErrSqrtPriceLimitX96TooLow
			return
		}
	}

	exactInput := amountSpecified.Cmp(constants.BigZero) >= 0

	// keep track of swap state
	amountRemaining := new(big.Int).Set(amountSpecified)
	state.baseL = new(big.Int).Set(p.liquidity)
	state.reinvestL = new(big.Int).Set(p.reinvestLiquidity)
	state.amountCalculated = new(big.Int)
	state.sqrtP = p.sqrtRatioX96
	state.currentTick = p.currentTick

	var step StepComputations
	// continue swapping while specified input/output isn't satisfied or price limit not reached
	for amountRemaining.Cmp(constants.BigZero) != 0 && state.sqrtP.Cmp(sqrtPriceLimitX96) != 0 {
		// math calculations work with the assumption that the price diff is capped to 5%
		// since tick distance is uncapped between currentTick and nextTick
		// we use nextTick to satisfy our assumption with MAX_TICK_DISTANCE is set to be matched this condition
		if step.startSqrtP == nil {
			// first loop
			step.nextTick = p.ticks.nextInitializedTick(state.currentTick, zeroForOne)
		} else {
			step.nextTick = p.ticks.nextInitializedTick(step.nextTick, zeroForOne)
		}

		nextTick := step.nextTick
		if zeroForOne && nextTick < state.currentTick-MaxTickDistance {
			nextTick = state.currentTick - MaxTickDistance
		} else if !zeroForOne && nextTick > state.currentTick+MaxTickDistance {
			nextTick = state.currentTick + MaxTickDistance
		}

		step.startSqrtP = state.sqrtP
		step.nextSqrtP, err = umath.GetSqrtRatioAtTick(nextTick)
		if err != nil {
			return
		}

		targetSqrtP := step.nextSqrtP
		// ensure next sqrtP (and its corresponding tick) does not exceed price limit
		if !zeroForOne == (step.nextSqrtP.Cmp(sqrtPriceLimitX96) > 0) {
			targetSqrtP = sqrtPriceLimitX96
		}

		step.amountIn, step.amountOut, step.deltaL, state.sqrtP, err = math.ComputeSwapStep(
			new(big.Int).Add(state.baseL, state.reinvestL),
			state.sqrtP,
			targetSqrtP,
			amountRemaining,
			p.fee,
			exactInput,
			zeroForOne,
		)
		if err != nil {
			return
		}

		amountRemaining = amountRemaining.Sub(amountRemaining, step.amountIn)
		state.amountCalculated = state.amountCalculated.Add(state.amountCalculated, step.amountOut)
		state.reinvestL = state.reinvestL.Add(state.reinvestL, step.deltaL)

		if state.sqrtP.Cmp(step.nextSqrtP) != 0 {
			if state.sqrtP.Cmp(step.startSqrtP) != 0 {
				state.currentTick, err = umath.GetTickAtSqrtRatio(state.sqrtP)
				if err != nil {
					return
				}
			}
			break
		}

		if zeroForOne {
			state.currentTick = nextTick - 1
		} else {
			state.currentTick = nextTick
		}

		// if nextTick is not next initialized tick
		if nextTick != step.nextTick {
			continue
		}

		if liquidityNet, ok := p.ticks.GetTick(step.nextTick); ok {
			if zeroForOne {
				state.baseL = state.baseL.Sub(state.baseL, liquidityNet.ToBig())
			} else {
				state.baseL = state.baseL.Add(state.baseL, liquidityNet.ToBig())
			}
		}
	}
	return
}
