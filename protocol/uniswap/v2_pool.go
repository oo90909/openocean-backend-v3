package uniswap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/wrapper"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/core/types"
)

var (
	maxUint112 = new(big.Int).Sub(new(big.Int).Lsh(constants.BigOne, 112), constants.BigOne)
)

type uniswapV2State struct {
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
	Balance0 *big.Int `json:"b0"`
	Balance1 *big.Int `json:"b1"`
	Fee      *big.Int `json:"fee,omitempty"`
}

type uniswapV2LikeProtocol struct {
	protocol.BaseStatefulProtocol[uniswapV2State]

	token0 token.Token
	token1 token.Token
	fee    *Fee
}

/// implements state.MulticallStateAware

func (p *uniswapV2LikeProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	state := &uniswapV2State{
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Balance0: raws[1].(*big.Int),
		Balance1: raws[2].(*big.Int),
	}
	if len(raws) > 3 {
		fee := raws[3]
		if p.fee.Normalizer != nil {
			state.Fee = p.fee.Normalizer(fee)
		} else {
			state.Fee = fee.(*big.Int)
		}
	}
	return state
}

func (p *uniswapV2LikeProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	var calls []*multicall.ContractCall
	if p.Name() == string(name.Zenlink) {
		calls = []*multicall.ContractCall{mc.Call("getReserves0")}
	} else {
		calls = []*multicall.ContractCall{mc.Call("getReserves")}
	}
	calls = append(calls,
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	)
	if p.fee.NumeratorCall != nil {
		calls = append(calls, p.fee.NumeratorCall(p.Address()))
	}
	if p.fee.NumeratorCallTokens != nil {
		calls = append(calls, p.fee.NumeratorCallTokens(p.token0, p.token1))
	}
	return calls
}

func (p *uniswapV2LikeProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV2LikeProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}

	inReserve, outReserve := state.Reserve0, state.Reserve1
	targetBalance := state.Balance1
	if from.Equals(p.token1) {
		inReserve, outReserve = outReserve, inReserve
		targetBalance = state.Balance0
	}
	if targetBalance != nil && targetBalance.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	fn := state.Fee
	if fn == nil {
		fn = new(big.Int).SetUint64(p.fee.Numerator)
	}
	fd := new(big.Int).SetUint64(p.fee.Denominator)
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(maxUint112) > 0 {
			return constants.BigZero, gas, nil
		}
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))              // input * (fd - fn)
		numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
		denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
		output := new(big.Int).Div(numerator, denominator)
		if targetBalance != nil && output.Cmp(targetBalance) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *uniswapV2LikeProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	_, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}
	receiver := p.Receiver(b, args)

	state := p.StaleState() // should never be nil if the BuildCalls() is called
	fn := state.Fee
	if fn == nil {
		fn = new(big.Int).SetUint64(p.fee.Numerator)
	}
	fd := new(big.Int).SetUint64(p.fee.Denominator)
	call := b.UniswapV2Call(p.Address(), from, to, trade.UniswapV2Fee{Numerator: fn, Denominator: fd}, receiver, trade.UniswapV2CallOption{
		Frax:           p.Name() == string(name.Frax) || p.Name() == string(name.Fraxswap),
		NoCalldata:     p.Name() == string(name.Bakery) || p.Name() == string(name.Zenlink),
		SimpleReserves: p.Name() == string(name.Zenlink),
	})

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *uniswapV2LikeProtocol) Identifier() string {
	return p.Factory().(*UniswapV2LikeProtocolFactory).identifier(p.token0, p.token1)
}

func (p *uniswapV2LikeProtocol) processLog(s *uniswapV2State, log *types.Log, header *types.Header) (*uniswapV2State, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.UniswapV2PoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		return &uniswapV2State{
			Reserve0: sync.Reserve0,
			Reserve1: sync.Reserve1,
			Balance0: sync.Reserve0,
			Balance1: sync.Reserve1,
			Fee:      s.Fee,
		}, nil
	}
	if log.Topics[0] == FeePoolAbi.Events["LpFeeUpdated"].ID {
		event := new(uniswap.FeePoolLpFeeUpdated)
		if err := state.Unpack(event, "LpFeeUpdated", FeePoolAbi, log); err != nil {
			return nil, err
		}
		return &uniswapV2State{
			Reserve0: s.Reserve0,
			Reserve1: s.Reserve1,
			Balance0: s.Balance0,
			Balance1: s.Balance1,
			Fee:      event.Fee,
		}, nil
	}
	return nil, nil
}

func (p *uniswapV2LikeProtocol) DisableUniswapV2Call() bool {
	switch p.Name() {
	case string(name.Frax), string(name.Bakery), string(name.Zenlink), string(name.Fraxswap):
		return true
	default:
		return p.ChainId().DisableUniswapV2Call()
	}
}

func (p *uniswapV2LikeProtocol) AppendUniswapV2Pool(b *trade.CallsBuilder, from, to token.Token, next any) {
	if !b.Flags.IsSet(trade.DisableUniswapV2Caller) {
		if b.UniswapV2Pools == nil {
			b.UniswapV2Pools = make([]*big.Int, 0)
		}
		state := p.StaleState() // should never be nil if the BuildCalls() is called
		fn := state.Fee
		if fn == nil {
			fn = new(big.Int).SetUint64(p.fee.Numerator)
		}
		fd := new(big.Int).SetUint64(p.fee.Denominator)
		pool := trade.EncodeUniswapV2Pool(
			p.Address(),
			from,
			to,
			trade.UniswapV2Fee{Numerator: fn, Denominator: fd},
			trade.UniswapV2CallOption{Unwrap: to.Equals(b.Request.Out.Wrapped()) && slices.Every(next.([]protocol.Protocol), func(_ int, p protocol.Protocol) bool {
				_, ok := p.(*wrapper.NativeWrapper)
				return ok
			})},
		)
		b.UniswapV2Pools = append(b.UniswapV2Pools, pool)
	}
}
