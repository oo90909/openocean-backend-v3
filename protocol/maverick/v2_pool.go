package maverick

import (
	"math"
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/maverick"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type maverickV2Protocol struct {
	protocol.BaseStatefulProtocol[maverickV2State]

	binCounter uint32
	tokenA     token.Token
	tokenB     token.Token
}

func (p *maverickV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &maverickV2State{
		Fees:        []*big.Int{raws[0].(*big.Int), raws[1].(*big.Int)},
		Lookback:    raws[2].(*big.Int),
		TickSpacing: raws[3].(*big.Int),
	}

	bins := make(v2Bins)
	ticks := make(v2Ticks)
	for i, r := range raws[4:] {
		var state maverick.IMaverickV2PoolLensPoolState
		abi.ConvertType(r, &state)
		if i == 0 {
			s.ReserveA = state.State.ReserveA
			s.ReserveB = state.State.ReserveB
			s.LastTwa = big.NewInt(state.State.LastTwaD8)
			s.LastLogPrice = big.NewInt(state.State.LastLogPriceD8)
			s.LastTimestamp = state.State.LastTimestamp
			s.ActiveTick = state.State.ActiveTick
			s.BinCounter = state.State.BinCounter
			s.ProtocolFeeRatio = new(big.Int).SetUint64(uint64(state.State.ProtocolFeeRatioD3))
		}

		for j, bin := range state.BinStateMapping {
			if j > 0 {
				bins[uint32(j)] = v2Bin{
					MergeBinBalance: bin.MergeBinBalance,
					TickBalance:     bin.TickBalance,
					TotalSupply:     bin.TotalSupply,
					Kind:            bin.Kind,
					Tick:            bin.Tick,
					MergeId:         bin.MergeId,
				}
				tick := state.TickStateMapping[j]
				ticks[bin.Tick] = v2Tick{
					ReserveA:     tick.ReserveA,
					ReserveB:     tick.ReserveB,
					TotalSupply:  tick.TotalSupply,
					BinIdsByTick: tick.BinIdsByTick,
				}
			}
		}
	}
	s.Bins = bins
	s.Ticks = ticks
	p.binCounter = s.BinCounter

	return s
}

func (p *maverickV2Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("fee", true),
		mc.Call("fee", false),
		mc.Call("lookback"),
		mc.Call("tickSpacing"),
	}

	lens := multicall.NewContract(p.Factory().(*MaverickV2ProtocolFactory).lens, abis.Get(maverick.MaverickV2PoolLensABI))
	for i := uint32(0); i < p.binCounter/5000+1; i++ {
		calls = append(calls, lens.Call("getFullPoolState", p.Address(), i*5000, (i+1)*5000))
	}
	return calls
}

func (p *maverickV2Protocol) Supports(t token.Token) bool {
	return p.tokenA.Equals(t) || p.tokenB.Equals(t)
}

func (p *maverickV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *maverickV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	exactOuput := args.NextRequireExactInput()
	if exactOuput {
		amount = new(big.Int).Set(args.Output)
	} else if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	tickLimit := math.MaxInt32
	if to.SortsBefore(from) {
		tickLimit = math.MinInt32
	}
	data, _ := abi.Arguments{abi.Argument{Type: abis.AddressType}}.Pack(common.HexToAddress(p.Factory().Id()))
	data, _ = p.Abi.Pack(
		"swap",
		receiver,
		maverick.IMaverickV2PoolSwapParams{
			Amount:      amount,
			TokenAIn:    from.SortsBefore(to),
			ExactOutput: exactOuput,
			TickLimit:   int32(tickLimit),
		},
		data,
	)

	call := b.BuildCallWithTarget(data, p.Address())
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, big.NewInt(4+32))
	}
}

func (p *maverickV2Protocol) Identifier() string {
	return p.Factory().(*MaverickV2ProtocolFactory).identifier(p.tokenA, p.tokenB)
}

func (p *maverickV2Protocol) Preflight() bool {
	if p.binCounter > 0 {
		return false
	}
	state := p.StaleState()
	if state != nil {
		p.binCounter = state.BinCounter
		return false
	}
	return true
}

func (p *maverickV2Protocol) SetPreflight(raw any, blockNumber uint64) {
	var state maverick.IMaverickV2PoolState
	abi.ConvertType(raw.([]any)[0], &state)
	p.binCounter = state.BinCounter
}

func (p *maverickV2Protocol) PreflightCalls() []*multicall.ContractCall {
	return []*multicall.ContractCall{multicall.NewContract(p.Address(), p.Abi).Call("getState")}
}

func (p *maverickV2Protocol) processLog(s *maverickV2State, log *types.Log, header *types.Header) (*maverickV2State, error) {
	switch log.Topics[0] {
	case p.Abi.Events["PoolSwap"].ID:
		event := new(maverick.MaverickV2PoolPoolSwap)
		if err := state.Unpack(event, "PoolSwap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event, header, p.tokenA, p.tokenB)
	case p.Abi.Events["PoolAddLiquidity"].ID, p.Abi.Events["PoolRemoveLiquidity"].ID:
		return nil, state.ErrInvalidLogReceived // TODO handling liuqidity events
	default:
		return nil, nil
	}
}
