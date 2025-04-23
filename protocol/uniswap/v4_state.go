package uniswap

import (
	"context"
	"math/big"
	"time"

	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	ke "backend.v3/protocol/kyber/entities"
	"backend.v3/protocol/rfq"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/shurcooL/graphql"
)

type v4ProtocolFee uint16

func v4ProtocolFees(value *big.Int) []v4ProtocolFee {
	return []v4ProtocolFee{
		v4ProtocolFee(value.Uint64() & 0xfff),
		v4ProtocolFee(value.Uint64() >> 12),
	}
}

func (f v4ProtocolFee) swapFee(lpFee *big.Int) uint64 {
	if f == 0 {
		return lpFee.Uint64()
	}
	// protocolFee + lpFee - (protocolFee * lpFee / 1_000_000)
	fee := new(big.Int).Add(big.NewInt(int64(f)), lpFee)
	numerator := new(big.Int).Mul(big.NewInt(int64(f)), lpFee)
	return fee.Sub(fee, numerator.Quo(numerator, constants.BigPows[6])).Uint64()
}

type uniswapV4State struct {
	SqrtPriceX96 *big.Int                     `json:"sqrtX96"`
	Tick         *big.Int                     `json:"tick"`
	ProtocolFees []v4ProtocolFee              `json:"pf"`
	LpFee        *big.Int                     `json:"lf"`
	Liquidity    *big.Int                     `json:"liq"`
	TickSpacing  *big.Int                     `json:"tickSpacing"`
	Ticks        *rfq.OffchainState[ke.Ticks] `json:"ticks,omitempty"` // reuse kyber's ticks implementation

	ticks ke.Ticks // transient holder for ticks
}

func (s *uniswapV4State) NewPool(from, token0, token1 token.Token) *entities.Pool {
	var protocolFee v4ProtocolFee
	if from.Equals(token0) {
		protocolFee = s.ProtocolFees[0]
	} else {
		protocolFee = s.ProtocolFees[1]
	}
	ticks := s.Ticks.Get()
	return entities.NewPool(token0, token1, protocolFee.swapFee(s.LpFee), s.SqrtPriceX96, s.Liquidity, int(s.Tick.Int64()), int(s.TickSpacing.Int64()), *ticks, *ticks, false)
}

func (s *uniswapV4State) ModifyLiquidity(event *uniswap.UniswapV4PoolManagerModifyLiquidity) (*uniswapV4State, error) {
	tickLower := int(event.TickLower.Int64())
	tickUpper := int(event.TickUpper.Int64())

	if s.Ticks.Get() == nil {
		// the ticks is stilling being loaded, corner case
		return nil, entities.ErrTickNotFound
	}
	liquidityDelta := event.LiquidityDelta
	ticks := *s.Ticks.Get()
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
		ticks:        ticks,
	}, nil
}

func hasSwapPermission(hook common.Address) bool {
	flags := uint64(hook[common.AddressLength-1]) | uint64(hook[common.AddressLength-2])<<8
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

type V4TickQuery func(c *graphql.Client, skip int, poolIds ...string) ([]V4GraphTick, error)

var defaultV4TickQuery V4TickQuery = func(c *graphql.Client, skip int, poolIds ...string) ([]V4GraphTick, error) {
	var q struct {
		Ticks []V4GraphTick `graphql:"ticks(first: 1000, skip: $skip, orderBy: tickIdx, orderDirection: asc, where: {poolAddress_in: $poolIds})"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := c.Query(ctx, &q, map[string]any{"skip": graphql.Int(skip), "poolIds": poolIds})
	if err != nil {
		return nil, err
	}
	return q.Ticks, nil
}
