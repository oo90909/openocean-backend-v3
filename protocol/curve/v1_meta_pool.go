package curve

import (
	"math/big"
	"slices"
	"strings"

	"backend.v3/abis/generated/curve"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type curveV1MetaProtocol struct {
	curveV1Protocol

	base       *curveV1Protocol
	metaTokens []token.Token

	// this will only be accessed in processLog(), so no lock is required
	baseState *curveV1State
}

func (p *curveV1MetaProtocol) Backends() []protocol.Protocol {
	return []protocol.Protocol{p.base}
}

func (p *curveV1MetaProtocol) NormalizeState(raw any, blockNumber uint64) any {
	s := p.curveV1Protocol.NormalizeState(raw, blockNumber).(*curveV1State)
	if p.config.CacheVirtualPrice {
		raws := raw.([]any)
		raws = raws[len(raws)-2:] // slice to the last two fields
		s.BaseVirtualPrice = raws[0].(*big.Int)
		s.BaseCacheUpdated = raws[1].(*big.Int)
	}
	return s
}

func (p *curveV1MetaProtocol) Calls() []*multicall.ContractCall {
	calls := p.curveV1Protocol.Calls()
	if p.config.CacheVirtualPrice {
		mc := multicall.NewContract(p.Address(), p.Abi)
		calls = append(calls, mc.Call("base_virtual_price"), mc.Call("base_cache_updated"))
	}
	return calls
}

func (p *curveV1MetaProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *curveV1MetaProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	base := p.base.State(blockNumber)
	state := p.State(blockNumber)
	if base == nil || state == nil {
		return nil
	}

	i := slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(to) })
	var gas *big.Int
	if p.config.Gas > 0 {
		gas = new(big.Int).SetUint64(p.config.Gas)
	} else {
		gas = big.NewInt(280_000)
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		dy, _ := state.getDyUnderlying(base, i, j, input, nil)
		return dy, gas, nil
	}
}

var v1MetaExecutorAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "stateMutability": "nonpayable",
        "type": "function",
        "name": "exchange_underlying",
        "inputs": [
            {
                "name": "_pool",
                "type": "address"
            },
            {
                "name": "_i",
                "type": "int128"
            },
            {
                "name": "_j",
                "type": "int128"
            },
            {
                "name": "_dx",
                "type": "uint256"
            },
            {
                "name": "_min_dy",
                "type": "uint256"
            }
        ],
        "outputs": [
            {
                "name": "",
                "type": "uint256"
            }
        ]
    }
]`))

func (p *curveV1MetaProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	i := slices.IndexFunc(p.metaTokens, func(t token.Token) bool { return t.Equals(from) })
	j := slices.IndexFunc(p.metaTokens, func(t token.Token) bool { return t.Equals(to) })

	var data []byte
	var bias *big.Int
	var target common.Address
	if p.config.MetaExecutor != constants.ZeroAddress {
		data, _ = v1MetaExecutorAbi.Pack("exchange_underlying", p.Address(), big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)
		bias = big.NewInt(4 + 32*3)
		target = p.config.MetaExecutor
	} else {
		data, _ = p.Abi.Pack("exchange_underlying", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)
		bias = big.NewInt(4 + 32*2)
		target = p.Address()
	}
	call := b.BuildCallWithTarget(data, target)

	approve, approveBias := b.SafeApproveCall(from, target, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *curveV1MetaProtocol) processLog(s *curveV1State, log *types.Log, header *types.Header) (*curveV1State, error) {
	if log.Address != p.Address() {
		// token transfer logs
		if ok, from, _ := state.UnpackTokenTransfer(log); ok && from == p.Address() {
			p.lastTransfer = log.Address
		}
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["NewFee"].ID {
		event := new(curve.CurveV1MetaPoolNewFee)
		if err := state.Unpack(event, "NewFee", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaNewFee(event)
	}

	base := p.baseState
	if base == nil {
		base = p.base.State(log.BlockNumber)
	}

	switch log.Topics[0] {
	case p.Abi.Events["AddLiquidity"].ID:
		event := new(curve.CurveV1MetaPoolAddLiquidity)
		if err := state.Unpack(event, "AddLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaAddLiquidity(event, base, header)
	case p.Abi.Events["RemoveLiquidity"].ID:
		event := new(curve.CurveV1MetaPoolRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaRemoveLiquidity(event)
	case p.Abi.Events["RemoveLiquidityImbalance"].ID:
		event := new(curve.CurveV1MetaPoolRemoveLiquidityImbalance)
		if err := state.Unpack(event, "RemoveLiquidityImbalance", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaRemoveLiquidityImbalance(event, base, header)
	case p.Abi.Events["RemoveLiquidityOne"].ID:
		i := slices.IndexFunc(p.LogSubscriberConfig.Transfers, func(t token.Token) bool { return t.Address() == p.lastTransfer })
		if i < 0 {
			p.Logger.Warn().Stringer("hash", log.BlockHash).Stringer("log", log.Topics[0]).Msg("invalid RemoveLiquidityOne log")
			return nil, nil
		}
		defer func() {
			p.lastTransfer = p.Factory().ChainId().NativeAddress()
		}()
		event := new(curve.CurveV1MetaPoolRemoveLiquidityOne)
		if err := state.Unpack(event, "RemoveLiquidityOne", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaRemoveLiquidityOne(event, i, base, header)
	case p.Abi.Events["TokenExchange"].ID:
		event := new(curve.CurveV1MetaPoolTokenExchange)
		if err := state.Unpack(event, "TokenExchange", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaTokenExchange(event, base, header)

	case p.Abi.Events["TokenExchangeUnderlying"].ID:
		event := new(curve.CurveV1MetaPoolTokenExchangeUnderlying)
		if err := state.Unpack(event, "TokenExchangeUnderlying", p.Abi, log); err != nil {
			return nil, err
		}
		defer func() { p.baseState = nil }()
		return s.onMetaTokenExchangeUnderlying(event, base, header)
	default:
		return nil, nil
	}
}
