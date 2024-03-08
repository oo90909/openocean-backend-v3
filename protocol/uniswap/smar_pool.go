package uniswap

import (
	"math/big"
	"strings"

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
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var routerAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "uint256",
                "name": "_amountIn",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_amountOutMin",
                "type": "uint256"
            },
            {
                "internalType": "address[]",
                "name": "_path",
                "type": "address[]"
            },
            {
                "internalType": "address",
                "name": "_to",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "_deadline",
                "type": "uint256"
            }
        ],
        "name": "swapExactTokensForTokens",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "amountOut_",
                "type": "uint256"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

type smarProtocol struct {
	protocol.BaseStatefulProtocol[smarState]

	token0 token.Token
	token1 token.Token
	legacy bool
}

/// implements state.MulticallStateAware

func (p *smarProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	fictiveReserves := raws[1].([]any)
	priceAverage := raws[2].([]any)

	state := &smarState{
		Legacy:                p.legacy,
		Reserve0:              reserves[0].(*big.Int),
		Reserve1:              reserves[1].(*big.Int),
		FictiveReserve0:       fictiveReserves[0].(*big.Int),
		FictiveReserve1:       fictiveReserves[1].(*big.Int),
		PriceAverage0:         priceAverage[0].(*big.Int),
		PriceAverage1:         priceAverage[1].(*big.Int),
		PriceAverageTimestamp: priceAverage[2].(*big.Int).Int64(),
	}
	if p.legacy {
		state.FeesBase = legacyFeesBase
		state.FeesLp = legacyFeesLp
		state.FeesPool = legacyFeesPool
	} else {
		pairFees := raws[3].([]any)
		state.FeesBase = defaultFeesBase
		state.FeesLp = pairFees[0].(*big.Int)
		state.FeesPool = pairFees[1].(*big.Int)
	}
	return state
}

func (p *smarProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("getReserves"),
		mc.Call("getFictiveReserves"),
		mc.Call("getPriceAverage"),
	}
	if !p.legacy {
		calls = append(calls, mc.Call("getPairFees"))
	}
	return calls
}

func (p *smarProtocol) Preflight() bool {
	if p.ChainId() == chain.Eth {
		if p.legacy {
			return false
		}
		state := p.StaleState()
		if state != nil {
			p.legacy = state.Legacy
			return false
		}
		return true
	}
	return false
}

func (p *smarProtocol) SetPreflight(raw any, blockNumber uint64) {
	factory := raw.([]any)[0].(common.Address)
	p.legacy = factory != p.Factory().(*SmarProtocolFactory).Address
}

func (p *smarProtocol) PreflightCalls() []*multicall.ContractCall {
	return []*multicall.ContractCall{multicall.NewContract(p.Address(), p.Abi).Call("factory")}
}

func (p *smarProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *smarProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, from.SortsBefore(to)), gas, nil
	}
}

func (p *smarProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, _ := b.SingleAndDirectRoute()
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}

	router := p.Factory().(*SmarProtocolFactory).router
	data, _ := routerAbi.Pack("swapExactTokensForTokens", amount, constants.BigZero, []common.Address{from.Address(), to.Address()}, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, router)
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, router, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *smarProtocol) Identifier() string {
	return p.Factory().(*SmarProtocolFactory).identifier(p.token0, p.token1)
}

func (p *smarProtocol) processLog(s *smarState, log *types.Log, header *types.Header) (*smarState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Sync"].ID:
		sync := new(uniswap.SmarPoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		return &smarState{
			Legacy:                s.Legacy,
			Reserve0:              sync.Reserve0,
			Reserve1:              sync.Reserve1,
			FictiveReserve0:       sync.FictiveReserve0,
			FictiveReserve1:       sync.FictiveReserve1,
			PriceAverage0:         sync.PriceAverage0,
			PriceAverage1:         sync.PriceAverage1,
			PriceAverageTimestamp: int64(header.Time),
			FeesBase:              s.FeesBase,
			FeesLp:                s.FeesLp,
			FeesPool:              s.FeesPool,
		}, nil
	case p.Abi.Events["FeesChanged"].ID:
		event := new(uniswap.SmarPoolFeesChanged)
		if err := state.Unpack(event, "FeesChanged", p.Abi, log); err != nil {
			return nil, err
		}
		return &smarState{
			Legacy:                s.Legacy,
			Reserve0:              s.Reserve0,
			Reserve1:              s.Reserve1,
			FictiveReserve0:       s.FictiveReserve0,
			FictiveReserve1:       s.FictiveReserve1,
			PriceAverage0:         s.PriceAverage0,
			PriceAverage1:         s.PriceAverage1,
			PriceAverageTimestamp: s.PriceAverageTimestamp,
			FeesBase:              s.FeesBase,
			FeesLp:                event.FeesLP,
			FeesPool:              event.FeesPool,
		}, nil
	default:
		return nil, nil
	}
}
