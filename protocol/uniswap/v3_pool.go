package uniswap

import (
	"fmt"
	"math/big"
	"strings"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/protocol/wrapper"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var routerABI, _ = abi.JSON(strings.NewReader(`[
  {
    "type": "function",
    "name": "exactInputSellAEROSTRAT",
    "stateMutability": "nonpayable",
    "inputs": [
      {
        "name": "params",
        "type": "tuple",
        "components": [
          {
            "name": "tokenIn",
            "type": "address"
          },
          {
            "name": "tokenOut",
            "type": "address"
          },
          {
            "name": "tickSpacing",
            "type": "int24"
          },
          {
            "name": "recipient",
            "type": "address"
          },
          {
            "name": "deadline",
            "type": "uint256"
          },
          {
            "name": "amountIn",
            "type": "uint256"
          },
          {
            "name": "amountOutMinimum",
            "type": "uint256"
          },
          {
            "name": "sqrtPriceLimitX96",
            "type": "uint160"
          }
        ]
      }
    ],
    "outputs": [
      {
        "name": "amountOut",
        "type": "uint256"
      }
    ]
  }
]`))

const failuresThreshold uint32 = 30

var (
	BASE_AERODROMECL_TOKEN = common.HexToAddress("0x1a85b97f8b0e1cee4d5500e093f5970a2aeb3fb8")
	ROUTER_AEROSTRAT       = common.HexToAddress("0x429aC0b9C4690D6074330b7c8ab45520a87fdfaf")
)

type uniswapV3Protocol struct {
	protocol.BaseStatefulProtocol[uniswapV3State]

	token0      token.Token
	token1      token.Token
	fee         uint64
	config      *V3Config
	bitmapRange atomic.Int32
	tickSpacing int
	purged      atomic.Bool
	failures    atomic.Uint32
}

func (p *uniswapV3Protocol) amplifyBitmapQueryRange(current int32) bool {
	maxBitmapQueryRange := math.MaxBitmapQueryRange
	if s := p.StaleState(); s != nil {
		maxBitmapQueryRange = s.Pool.MaxBitmapQueryRange()
	}
	target := min(current*2, maxBitmapQueryRange)
	if target > current {
		return p.bitmapRange.CompareAndSwap(current, target)
	}
	return false
}

func (p *uniswapV3Protocol) NillableOnError(err error) bool {
	if f := p.Factory().(*UniswapV3ProtocolFactory); f.Abi == SolidlyV3FactoryAbi && p.purged.CompareAndSwap(false, true) {
		// check if this pool is dirty for SolidlyV3 like
		go p.purge(f)
	}
	// TODO check error type
	br := entities.ShrinkBitmapQueryRange(p.bitmapRange.Load())
	p.bitmapRange.Store(br) // reset the query range to avoid `out of gas`
	if p.failures.Add(1) == failuresThreshold {
		p.Logger.Warn().Msg("state fetch failed too many times, suspend quote")
	}
	return false
}

func (p *uniswapV3Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	normalizer := p.config.StatePoolNormalizer
	if normalizer == nil {
		normalizer = UniswapV3StatePoolNormalizer
	}
	pool := normalizer(raws[0]).Ensure(p.bitmapQueryRange())
	br := p.bitmapRange.Load()
	if pool.RequireAmplifyBitmapQueryRange(br) && p.amplifyBitmapQueryRange(br) {
		return nil
	}

	fee := new(big.Int)
	if p.config.Fee != nil {
		fee = p.config.Fee.Normalizer(raws[3])
	}
	p.failures.Store(0)

	return &uniswapV3State{
		Pool:        pool,
		Balance0:    raws[1].(*big.Int),
		Balance1:    raws[2].(*big.Int),
		BitmapRange: br,
		Fee:         fee.Uint64(),
	}
}

func (p *uniswapV3Protocol) Calls() []*multicall.ContractCall {
	abi := p.config.StateMulticallAbi
	if abi == nil {
		abi = abis.Get(uniswap.V3StateMulticallABI)
	}
	mc := multicall.NewContract(p.config.StateMulticall, abi)

	if p.ChainId() == chain.Sei && p.tickSpacing >= 10 && p.Name() != string(name.KuraSwapV3) {
		low, high := math.BitmapRange(p.tickSpacing)
		return []*multicall.ContractCall{
			mc.Call(
				"getFullState",
				p.Factory().(*UniswapV3ProtocolFactory).Address,
				p.token0.Address(),
				p.token1.Address(),
				new(big.Int).SetUint64(p.fee),
				low,
				high,
			),
			multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
			multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		}
	}

	calls := []*multicall.ContractCall{
		mc.Call(
			"getFullStateWithRelativeBitmaps",
			p.Factory().(*UniswapV3ProtocolFactory).Address,
			p.token0.Address(),
			p.token1.Address(),
			new(big.Int).SetUint64(p.fee),
			p.bitmapQueryRange(),
			p.bitmapQueryRange(),
		),
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
	if p.config.Fee != nil {
		calls = append(calls, p.config.Fee.NumeratorCall(p.Address()))
	}
	return calls
}

func (p *uniswapV3Protocol) bitmapQueryRange() int16 {
	br := p.bitmapRange.Load()
	if br == 0 {
		if s := p.StaleState(); s != nil && s.BitmapRange != 0 {
			br = s.BitmapRange
		} else {
			br = p.defaultBitmapQueryRange()
		}
		p.bitmapRange.Store(br)
	}
	return int16(br)
}

func (p *uniswapV3Protocol) defaultBitmapQueryRange() int32 {
	if p.fee <= 500 {
		return 20 // TODO smallest fee/tickSpacing
	}
	return 12 // should be adequate for large tickSpacing
}

func (p *uniswapV3Protocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV3Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Pool.Liquidity.Sign() == 0 || p.failures.Load() >= failuresThreshold {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 120_000)
	fee := p.fee
	if state.Fee > 0 {
		fee = state.Fee
	}
	pool := state.Pool.NewPool(p.token0, p.token1, fee)
	var targetBalance *big.Int
	if from.SortsBefore(to) {
		targetBalance = state.Balance1
	} else {
		targetBalance = state.Balance0
	}
	isTaxToken := p.ChainId() == chain.Base && p.Name() == string(name.AerodromeCL)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if isTaxToken && from.Address() == BASE_AERODROMECL_TOKEN {
			sellInput := new(big.Int).Set(input)
			input = new(big.Int).Sub(input, sellInput.Div(sellInput.Mul(sellInput, constants.BigPows[3]), constants.FeeDenominator))
		}
		output, err := pool.GetOutputAmount(from, input, nil)
		// if entities.BitmapRangeError(err) && !p.Invalid() {
		// 	// TODO check remaing amount
		// 	if p.amplifyBitmapQueryRange(state.BitmapRange) {
		// 		p.Invalidate()
		// 	}
		// }
		if isTaxToken && to.Address() == BASE_AERODROMECL_TOKEN {
			buyAmount := new(big.Int).Set(output)
			output = new(big.Int).Sub(output, buyAmount.Div(buyAmount.Mul(buyAmount, constants.BigPows[3]), constants.FeeDenominator))
		}
		if output.Cmp(targetBalance) > 0 {
			output = constants.BigZero
		}
		return output, gas, err
	}
}

func (p *uniswapV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	if from.Address() == BASE_AERODROMECL_TOKEN {
		amount := constants.BigOne
		if b.FirstInRoute {
			amount = b.EffectiveInput()
		}
		data, _ := routerABI.Pack("exactInputSellAEROSTRAT", ExactInputSingleParams{
			TokenIn:           from.Address(),
			TokenOut:          to.Address(),
			TickSpacing:       big.NewInt(int64(p.tickSpacing)),
			Recipient:         receiver,
			Deadline:          big.NewInt(int64(time.Now().Add(300 * time.Second).Unix())),
			AmountIn:          amount,
			AmountOutMinimum:  constants.BigZero,
			SqrtPriceLimitX96: constants.BigZero,
		})
		call := b.BuildCallWithTarget(data, ROUTER_AEROSTRAT)
		approve, approveBias := b.SafeApproveCall(from, ROUTER_AEROSTRAT, amount)
		bias := big.NewInt(4 + 32*5)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		amount := constants.BigOne
		exactOuput := args.NextRequireExactInput()
		if exactOuput {
			amount = new(big.Int).Neg(args.Output)
		} else if b.FirstInRoute {
			amount = b.EffectiveInput()
		}
		call, bias := b.UniswapV3Call(p.Address(), from, to, p.fee, amount, receiver, int(p.config.Variant))
		if exactOuput || b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}

}

func (p *uniswapV3Protocol) Identifier() string {
	return p.Factory().(*UniswapV3ProtocolFactory).identifier(p.token0, p.token1, p.fee)
}

func (p *uniswapV3Protocol) processLog(s *uniswapV3State, log *types.Log, header *types.Header) (*uniswapV3State, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Mint"].ID:
		event := new(uniswap.UniswapV3PoolMint)
		if err := state.Unpack(event, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMint(event)
	case p.Abi.Events["Burn"].ID:
		event := new(uniswap.UniswapV3PoolBurn)
		if err := state.Unpack(event, "Burn", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurn(event)
	case p.Abi.Events["Flash"].ID:
		event := new(uniswap.UniswapV3PoolFlash)
		if err := state.Unpack(event, "Flash", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFlash(event)
	case p.Abi.Events["Collect"].ID:
		event := new(uniswap.UniswapV3PoolCollect)
		if err := state.Unpack(event, "Collect", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollect(event)
	case p.Abi.Events["CollectProtocol"].ID:
		event := new(uniswap.UniswapV3PoolCollectProtocol)
		if err := state.Unpack(event, "CollectProtocol", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollectProtocol(event)
	case p.Abi.Events["Swap"].ID:
		event := new(uniswap.UniswapV3PoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event)
	case p.Abi.Events["Swap0"].ID:
		event := new(uniswap.UniswapV3PoolSwap0)
		if err := state.Unpack(event, "Swap0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap0(event)
	case p.Abi.Events["FeeAdjustment"].ID:
		event := new(uniswap.UniswapV3PoolFeeAdjustment)
		if err := state.Unpack(event, "FeeAdjustment", p.Abi, log); err != nil {
			return nil, err
		}
		return &uniswapV3State{
			Pool:        s.Pool,
			Balance0:    s.Balance0,
			Balance1:    s.Balance1,
			BitmapRange: s.BitmapRange,
			Fee:         event.NewFee.Uint64(),
		}, nil
	case SolidlyV3PoolAbi.Events["SetFee"].ID:
		event := new(uniswap.SolidlyV3PoolSetFee)
		if err := state.Unpack(event, "SetFee", SolidlyV3PoolAbi, log); err != nil {
			return nil, err
		}
		return &uniswapV3State{
			Pool:        s.Pool,
			Balance0:    s.Balance0,
			Balance1:    s.Balance1,
			BitmapRange: s.BitmapRange,
			Fee:         event.FeeNew.Uint64(),
		}, nil
	default:
		return nil, nil
	}
}

func (p *uniswapV3Protocol) DisableUniswapV3Call() bool {
	return p.ChainId().DisableUniswapV3Call() || p.Name() != string(name.UniswapV3) // TODO support PancakeV3 and other v3 clones
}

func (p *uniswapV3Protocol) AppendUniswapV3Pool(b *trade.CallsBuilder, from, to token.Token, prev, next any) {
	if !b.Flags.IsSet(trade.DisableUniswapV3Caller) {
		if b.UniswapV3Pools == nil {
			b.UniswapV3Pools = make([]*big.Int, 0)
		}
		pool := trade.EncodeUniswapV3Pool(
			p.Address(),
			from.SortsBefore(to),
			from.Equals(b.Request.In.Wrapped()) && slices.Every(prev.([]protocol.Protocol), func(_ int, p protocol.Protocol) bool {
				_, ok := p.(*wrapper.NativeWrapper)
				return ok
			}),
			to.Equals(b.Request.Out.Wrapped()) && slices.Every(next.([]protocol.Protocol), func(_ int, p protocol.Protocol) bool {
				_, ok := p.(*wrapper.NativeWrapper)
				return ok
			}),
		)
		b.UniswapV3Pools = append(b.UniswapV3Pools, pool)
	}
}

type solidlyV3Protocol struct {
	*uniswapV3Protocol
}

func (p *solidlyV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	zeroForOne := from.SortsBefore(to)
	var limit *big.Int
	if zeroForOne {
		limit = new(big.Int).Add(math.MinSqrtRatio, constants.BigOne)
	} else {
		limit = new(big.Int).Sub(math.MaxSqrtRatio, constants.BigOne)
	}
	data, _ := p.Abi.Pack("swap6", receiver, zeroForOne, amount, limit)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *uniswapV3Protocol) ProtocolFee(from, to token.Token) float64 {
	var fee float64
	fn := new(big.Float).SetUint64(p.fee)
	if s := p.StaleState(); s != nil && s.Fee > 0 {
		fn.SetUint64(s.Fee)
	}
	fee, _ = fn.Quo(fn, new(big.Float).SetUint64(math.MaxFee)).Float64()
	return fee
}

func (p *uniswapV3Protocol) Preflight() bool {
	if p.tickSpacing > 0 {
		return false
	}
	state := p.StaleState()
	if state != nil {
		p.tickSpacing = int(state.Pool.TickSpacing.Int64())
		return false
	}
	return true
}

func (p *uniswapV3Protocol) SetPreflight(raw any, blockNumber uint64) {
	tickSpacing := raw.([]any)[0].(*big.Int)
	p.tickSpacing = int(tickSpacing.Int64())
}

func (p *uniswapV3Protocol) PreflightCalls() []*multicall.ContractCall {
	return []*multicall.ContractCall{multicall.NewContract(p.Address(), p.Abi).Call("tickSpacing")}
}

func (p *uniswapV3Protocol) purge(f *UniswapV3ProtocolFactory) (err error) {
	defer func() {
		if err != nil {
			p.purged.Store(false)
		}
	}()

	c, err := uniswap.NewSolidlyV3FactoryCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		p.Logger.Warn().Err(err).Msg("failed to purge pool")
		return
	}

	token0, token1 := p.token0.Address(), p.token1.Address()
	ctx, cancel := config.RpcContext()
	defer cancel()
	pool, err := c.GetPool(&bind.CallOpts{Context: ctx}, token0, token1, new(big.Int).SetUint64(p.fee))
	if err != nil {
		p.Logger.Warn().Err(err).Msg("failed to purge pool")
		return
	}

	if pool != p.Address() {
		p.Logger.Info().Stringer("token0", token0).Stringer("token1", token1).Uint64("fee", p.fee).Msg("dirty pool")
		pair := fmt.Sprintf("%s%s%s%s%d", token0, constants.PairSep, token1, constants.PairSep, p.fee)
		f.nilsInStorage.Add(pair)
		f.protocols.Remove(pair)
	}
	return
}
