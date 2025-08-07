package algebra

import (
	"math/big"
	"sync/atomic"

	"backend.v3/abis"
	"backend.v3/abis/generated/algebra"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/core/types"
)

type algebraProtocol struct {
	protocol.BaseStatefulProtocol[algebraState]

	token0      token.Token
	token1      token.Token
	config      *Config
	bitmapRange atomic.Int32
	tickSpacing int
}

func (p *algebraProtocol) amplifyBitmapQueryRange(current int32) bool {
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

func (p *algebraProtocol) NillableOnError(err error) bool {
	// TODO check error type
	br := entities.ShrinkBitmapQueryRange(p.bitmapRange.Load())
	p.bitmapRange.Store(br) // reset the query range to avoid `out of gas`
	return false
}

func (p *algebraProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	normalizer := p.config.StatePoolNormalizer
	if normalizer == nil {
		normalizer = AlgebraStatePoolNormalizer
	}
	pool := normalizer(raws[0], p.config.FlatTicks).Ensure(p.bitmapQueryRange())
	br := p.bitmapRange.Load()
	if pool.RequireAmplifyBitmapQueryRange(br) && p.amplifyBitmapQueryRange(br) {
		return nil
	}
	return &algebraState{
		Pool:        pool,
		Balance0:    raws[1].(*big.Int),
		Balance1:    raws[2].(*big.Int),
		BitmapRange: br,
	}
}

func (p *algebraProtocol) Calls() []*multicall.ContractCall {
	abi := p.config.StateMulticallAbi
	if abi == nil {
		abi = abis.Get(algebra.AlgebraStateMulticallABI)
	}
	mc := multicall.NewContract(p.config.StateMulticall, abi)

	if (p.ChainId() == chain.Sei || p.ChainId() == chain.Hyper ||
		p.Name() == string(name.Atlantis)) && p.tickSpacing > 0 {
		low, high := math.BitmapRange(p.tickSpacing)
		return []*multicall.ContractCall{
			mc.Call(
				"getFullState",
				p.Factory().(*AlgebraProtocolFactory).Address,
				p.token0.Address(),
				p.token1.Address(),
				low,
				high,
			),
			multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
			multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		}
	}

	return []*multicall.ContractCall{
		mc.Call(
			"getFullStateWithRelativeBitmaps",
			p.Factory().(*AlgebraProtocolFactory).Address,
			p.token0.Address(),
			p.token1.Address(),
			p.bitmapQueryRange(),
			p.bitmapQueryRange(),
		),
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *algebraProtocol) bitmapQueryRange() int16 {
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

func (p *algebraProtocol) defaultBitmapQueryRange() int32 {
	if p.config.FlatTicks {
		return 1200 // TODO may need enlarge
	}
	return 60 // should be adequate?
}

func (p *algebraProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *algebraProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	fee := state.Pool.Fees[0]
	if len(state.Pool.Fees) > 1 && to.SortsBefore(from) {
		fee = state.Pool.Fees[1]
	}

	pool := state.Pool.NewPool(p.token0, p.token1, fee)
	var targetBalance *big.Int
	if from.SortsBefore(to) {
		targetBalance = state.Balance1
	} else {
		targetBalance = state.Balance0
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, err := pool.GetOutputAmount(from, input, nil)
		// if entities.BitmapRangeError(err) && !p.Invalid() {
		// 	// TODO check remaing amount
		// 	if p.amplifyBitmapQueryRange(state.BitmapRange) {
		// 		p.Invalidate()
		// 	}
		// }
		if output.Cmp(targetBalance) > 0 {
			output = constants.BigZero
		}
		return output, gas, err
	}
}

func (p *algebraProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	exactOuput := args.NextRequireExactInput()
	if exactOuput {
		amount = new(big.Int).Neg(args.Output)
	} else if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	call, bias := b.UniswapV3Call(p.Address(), from, to, 0, amount, receiver, int(p.config.Variant))
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}

func (p *algebraProtocol) Identifier() string {
	return p.Factory().(*AlgebraProtocolFactory).identifier(p.token0, p.token1)
}

func (p *algebraProtocol) processLog(s *algebraState, log *types.Log, header *types.Header) (*algebraState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Mint"].ID:
		event := new(algebra.AlgebraPoolMint)
		if err := state.Unpack(event, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMint(event)
	case p.Abi.Events["Burn"].ID:
		event := new(algebra.AlgebraPoolBurn)
		if err := state.Unpack(event, "Burn", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurn(event)
	case p.Abi.Events["Flash"].ID:
		event := new(algebra.AlgebraPoolFlash)
		if err := state.Unpack(event, "Flash", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFlash(event)
	case p.Abi.Events["Collect"].ID:
		event := new(algebra.AlgebraPoolCollect)
		if err := state.Unpack(event, "Collect", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollect(event)
	case p.Abi.Events["TickSpacing"].ID:
		event := new(algebra.AlgebraPoolTickSpacing)
		if err := state.Unpack(event, "TickSpacing", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onTickSpacing(event)
	case p.Abi.Events["Fee"].ID:
		event := new(algebra.AlgebraPoolFee)
		if err := state.Unpack(event, "Fee", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFees([]uint64{uint64(event.Fee)})
	case p.Abi.Events["Fee0"].ID:
		event := new(algebra.AlgebraPoolFee0)
		if err := state.Unpack(event, "Fee0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFees([]uint64{uint64(event.FeeZto), uint64(event.FeeOtz)})
	case p.Abi.Events["Swap"].ID:
		event := new(algebra.AlgebraPoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event)
	case p.Abi.Events["Burn0"].ID:
		event := new(algebra.AlgebraPoolBurn0)
		if err := state.Unpack(event, "Burn0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurn(&algebra.AlgebraPoolBurn{
			Owner:           event.Owner,
			BottomTick:      event.BottomTick,
			TopTick:         event.TopTick,
			LiquidityAmount: event.LiquidityAmount,
			Amount0:         event.Amount0,
			Amount1:         event.Amount1,
			Raw:             event.Raw,
		})
	case p.Abi.Events["Swap0"].ID:
		event := new(algebra.AlgebraPoolSwap0)
		if err := state.Unpack(event, "Swap0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(&algebra.AlgebraPoolSwap{
			Sender:    event.Sender,
			Recipient: event.Recipient,
			Amount0:   event.Amount0,
			Amount1:   event.Amount1,
			Price:     event.Price,
			Liquidity: event.Liquidity,
			Tick:      event.Tick,
			Raw:       event.Raw,
		})
	default:
		return nil, nil
	}
}

func (p *algebraProtocol) ProtocolFee(from, to token.Token) float64 {
	var fee float64
	if s := p.StaleState(); s != nil {
		fn := new(big.Float).SetUint64(s.Pool.Fees[0])
		if len(s.Pool.Fees) > 1 && to.SortsBefore(from) {
			fn.SetUint64(s.Pool.Fees[1])
		}
		fee, _ = fn.Quo(fn, new(big.Float).SetUint64(math.MaxFee)).Float64()
	}
	return fee
}

func (p *algebraProtocol) Preflight() bool {
	if p.tickSpacing > 0 {
		return false
	} else if p.config.FlatTicks {
		p.tickSpacing = 1
		return false
	}
	state := p.StaleState()
	if state != nil {
		p.tickSpacing = int(state.Pool.TickSpacing.Int64())
		return false
	}
	return true
}

func (p *algebraProtocol) SetPreflight(raw any, blockNumber uint64) {
	tickSpacing := raw.([]any)[0].(*big.Int)
	p.tickSpacing = int(tickSpacing.Int64())
}

func (p *algebraProtocol) PreflightCalls() []*multicall.ContractCall {
	return []*multicall.ContractCall{multicall.NewContract(p.Address(), p.Abi).Call("tickSpacing")}
}
