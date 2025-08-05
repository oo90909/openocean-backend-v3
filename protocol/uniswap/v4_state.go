package uniswap

import (
	"math/big"

	"backend.v3/constants"
	ke "backend.v3/protocol/kyber/entities"
	"backend.v3/protocol/rfq"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/token"
	"github.com/holiman/uint256"
	"github.com/shurcooL/graphql"
)

type ProtocolFee uint16

func ProtocolFees(value *big.Int) []ProtocolFee {
	return []ProtocolFee{
		ProtocolFee(value.Uint64() & 0xfff),
		ProtocolFee(value.Uint64() >> 12),
	}
}

func (f ProtocolFee) SwapFee(lpFee *big.Int) uint64 {
	if f == 0 {
		return lpFee.Uint64()
	}
	// protocolFee + lpFee - (protocolFee * lpFee / 1_000_000)
	fee := new(big.Int).Add(big.NewInt(int64(f)), lpFee)
	numerator := new(big.Int).Mul(big.NewInt(int64(f)), lpFee)
	return fee.Sub(fee, numerator.Quo(numerator, constants.BigPows[6])).Uint64()
}

type uniswapV4State struct {
	SqrtPriceX96 *big.Int                           `json:"sqrtX96"`
	Tick         *big.Int                           `json:"tick"`
	ProtocolFees []ProtocolFee                      `json:"pf"`
	LpFee        *big.Int                           `json:"lf"`
	Liquidity    *big.Int                           `json:"liq"`
	TickSpacing  *big.Int                           `json:"tickSpacing"`
	Ticks        *rfq.OffchainState[UniswapV4Ticks] `json:"ticks,omitempty"` // reuse kyber's ticks implementation

	ticks *UniswapV4Ticks // transient holder for ticks
}

func (s *uniswapV4State) NewPool(from, token0, token1 token.Token) *entities.Pool {
	var protocolFee ProtocolFee
	if from.Equals(token0) {
		protocolFee = s.ProtocolFees[0]
	} else {
		protocolFee = s.ProtocolFees[1]
	}
	ticks := s.Ticks.Get()
	return entities.NewPool(
		token0,
		token1,
		protocolFee.SwapFee(s.LpFee),
		uint256.MustFromBig(s.SqrtPriceX96),
		uint256.MustFromBig(s.Liquidity),
		int(s.Tick.Int64()),
		int(s.TickSpacing.Int64()),
		ticks,
		ticks,
		false,
	)
}

func (s *uniswapV4State) ModifyLiquidity(lower, upper, delta *big.Int) (*uniswapV4State, error) {
	tickLower := int(lower.Int64())
	tickUpper := int(upper.Int64())

	if s.Ticks.Get() == nil {
		// the ticks is stilling being loaded, corner case
		return nil, entities.ErrTickNotFound
	}
	liquidityDelta := delta
	ticks := s.Ticks.Get().ticks
	ticks = ticks.Update(tickLower, liquidityDelta, true)
	ticks = ticks.Update(tickUpper, liquidityDelta, false)

	tick := int(s.Tick.Int64())
	liquidity := s.Liquidity
	if tick > tickLower && tick < tickUpper {
		liquidity = new(big.Int).Add(liquidity, liquidityDelta)
	}

	return &uniswapV4State{
		SqrtPriceX96: s.SqrtPriceX96,
		Tick:         s.Tick,
		ProtocolFees: s.ProtocolFees,
		LpFee:        s.LpFee,
		Liquidity:    liquidity,
		TickSpacing:  s.TickSpacing,
		Ticks:        s.Ticks,
		ticks:        AsUniswapV4Ticks(ticks).Ensure(int(s.TickSpacing.Int64())),
	}, nil
}

func HasSwapPermission(hook []byte) bool {
	flags := uint64(hook[len(hook)-1]) | uint64(hook[len(hook)-2])<<8
	// TODO only check beforeSwap and afterSwap flags for now
	return (flags&(1<<7)) != 0 || (flags&(1<<6)) != 0
}

type V4GraphTick struct {
	PoolAddress    graphql.String
	TickIdx        graphql.String
	LiquidityNet   graphql.String
	LiquidityGross graphql.String
}

func (t *V4GraphTick) Tick() (tick ke.Tick) {
	tick.Index, _ = new(big.Int).SetString(string(t.TickIdx), 0)
	tick.LiquidityNet, _ = new(big.Int).SetString(string(t.LiquidityNet), 0)
	tick.LiquidityGross, _ = new(big.Int).SetString(string(t.LiquidityGross), 0)
	return
}
