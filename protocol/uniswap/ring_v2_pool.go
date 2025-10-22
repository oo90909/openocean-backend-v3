package uniswap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type ringV2State struct {
	Reserve0      *big.Int `json:"rsv0"`
	Reserve1      *big.Int `json:"rsv1"`
	Balance0      *big.Int `json:"b0"`
	Balance1      *big.Int `json:"b1"`
	Token0Balance *big.Int `json:"t0b"`
	Token1Balance *big.Int `json:"t1b"`
}

type ringV2Protocol struct {
	protocol.BaseStatefulProtocol[ringV2State]

	router   common.Address
	token0   token.Token
	token1   token.Token
	fwToken0 token.Token
	fwToken1 token.Token
	fee      *Fee
}

func (p *ringV2Protocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *ringV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	state := &ringV2State{
		Reserve0:      reserves[0].(*big.Int),
		Reserve1:      reserves[1].(*big.Int),
		Balance0:      raws[1].(*big.Int),
		Balance1:      raws[2].(*big.Int),
		Token0Balance: raws[3].(*big.Int),
		Token1Balance: raws[4].(*big.Int),
	}
	if p.fwToken1.SortsBefore(p.fwToken0) {
		state.Reserve0 = reserves[1].(*big.Int)
		state.Reserve1 = reserves[0].(*big.Int)
	}
	return state
}

func (p *ringV2Protocol) Calls() []*multicall.ContractCall {
	var calls = []*multicall.ContractCall{
		multicall.NewContract(p.Address(), p.Abi).Call("getReserves"),
		multicall.NewContract(p.fwToken0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.fwToken1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.fwToken0.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.fwToken1.Address()),
	}
	return calls
}

func (p *ringV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Sign() <= 0 || state.Reserve1.Sign() <= 0 {
		return nil
	}

	inReserve, outReserve := state.Reserve0, state.Reserve1
	targetBalance := BigIntMin(state.Balance1, state.Token1Balance)
	if from.Equals(p.token1) {
		inReserve, outReserve = outReserve, inReserve
		targetBalance = BigIntMin(state.Balance0, state.Token0Balance)
	}
	if targetBalance != nil && targetBalance.Sign() <= 0 {
		return nil
	}

	fn := new(big.Int).SetUint64(p.fee.Numerator)
	fd := new(big.Int).SetUint64(p.fee.Denominator)
	var gasUsed uint64
	if p.ChainId() == chain.Eth {
		gasUsed = 180_000
	} else {
		gasUsed = 200_000
	}
	gas := gasstation.GetOrDefault(p, gasUsed)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(constants.MaxUint112) > 0 {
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

func (p *ringV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	fwFrom, fwTo := p.fwToken0, p.fwToken1
	if from.Equals(p.token1) {
		fwFrom, fwTo = p.fwToken1, p.fwToken0
	}

	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *routerPath
	if v, ok := args.PrevValues()["ringPath"]; ok {
		path = v.(*routerPath)
		path.path = append(path.path, fwFrom.Address())
	} else {
		path = &routerPath{
			from:         from,
			amount:       amount,
			distribution: b.Distribution(),
			path:         []common.Address{fwFrom.Address()},
			firstInRoute: b.FirstInRoute,
		}
	}
	if singleRoute, _ := b.SingleAndDirectRoute(); singleRoute && len(args.Siblings) == 0 && len(args.Next) == 1 {
		if ringExchange, ok := args.Next[0].(*ringV2Protocol); ok && ringExchange.router == p.router {
			args.Values()["ringPath"] = path
			return
		}
	}
	path.path = append(path.path, fwTo.Address())

	receiver := p.Receiver(b, args)
	data, _ := routerAbi.Pack("swapExactTokensForTokens", path.amount, constants.BigZero, path.path, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.router)
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(path.from, p.router, path.amount)
	if path.firstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(path.from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, path.distribution)
	}
}

func (p *ringV2Protocol) Identifier() string {
	return p.Factory().(*RingV2ProtocolFactory).identifier(p.token0, p.token1)
}

func (p *ringV2Protocol) processLog(s *ringV2State, log *types.Log, header *types.Header) (*ringV2State, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.UniswapV2PoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		if p.fwToken0.SortsBefore(p.fwToken1) {
			return &ringV2State{
				Reserve0: sync.Reserve0,
				Reserve1: sync.Reserve1,
				Balance0: sync.Reserve0,
				Balance1: sync.Reserve1,
			}, nil
		} else {
			return &ringV2State{
				Reserve0: sync.Reserve1,
				Reserve1: sync.Reserve0,
				Balance0: sync.Reserve1,
				Balance1: sync.Reserve0,
			}, nil
		}
	}
	return nil, nil

}

func BigIntMin(a *big.Int, b *big.Int) *big.Int {
	if b == nil || a.Cmp(b) <= 0 {
		return a
	}
	return b
}
