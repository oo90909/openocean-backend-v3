package kyber

import (
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/kyber"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/kyber/entities"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
)

var stateAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "contract IPoolStorage",
                "name": "pool",
                "type": "address"
            },
            {
                "internalType": "int24",
                "name": "startTick",
                "type": "int24"
            },
            {
                "internalType": "uint32",
                "name": "length",
                "type": "uint32"
            }
        ],
        "name": "getTicksInRangeBidirection",
        "outputs": [
            {
                "components": [
                    {
                        "internalType": "int24",
                        "name": "tick",
                        "type": "int24"
                    },
                    {
                        "internalType": "int128",
                        "name": "liquidityNet",
                        "type": "int128"
                    },
                    {
                        "internalType": "uint128",
                        "name": "liquidityGross",
                        "type": "uint128"
                    }
                ],
                "internalType": "struct ITickLens.PopulatedTick[]",
                "name": "",
                "type": "tuple[]"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

type kyberElasticProtocol struct {
	protocol.BaseStatefulProtocol[elasticState]

	token0             token.Token
	token1             token.Token
	fee                uint64
	nearestCurrentTick *big.Int // preflight state
}

func (p *kyberElasticProtocol) NormalizeState(raw any, blockNumber uint64) any {
	defer func() {
		p.nearestCurrentTick = nil // clear the preflight state
	}()

	raws := raw.([]any)
	pool := raws[0].([]any)
	liquidity := raws[1].([]any)
	var ticks entities.Ticks
	abi.ConvertType(raws[3], &ticks)
	ticks = ticks.Normalize()
	return &elasticState{
		SqrtP:             pool[0].(*big.Int),
		CurrentTick:       pool[1].(*big.Int),
		BaseLiquidity:     liquidity[0].(*big.Int),
		ReinvestLiquidity: liquidity[1].(*big.Int),
		TickDistance:      raws[2].(*big.Int),
		Ticks:             ticks,
		Balance0:          raws[4].(*big.Int),
		Balance1:          raws[5].(*big.Int),
		TotalSupply:       raws[6].(*big.Int),
	}
}

func (p *kyberElasticProtocol) Calls() []*multicall.ContractCall {
	if p.nearestCurrentTick == nil {
		return nil
	}
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("getPoolState"),
		mc.Call("getLiquidityState"),
		mc.Call("tickDistance"),
		multicall.NewContract(p.Factory().(*KyberElasticProtocolFactory).state, &stateAbi).Call("getTicksInRangeBidirection", p.Address(), p.nearestCurrentTick, uint32(256)),
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.Address(), abis.Erc20Abi).Call("totalSupply"),
	}
	return calls
}

func (p *kyberElasticProtocol) Preflight() bool {
	return p.Invalid()
}

func (p *kyberElasticProtocol) SetPreflight(raw any, blockNumber uint64) {
	raws := raw.([]any)[0].([]any)
	p.nearestCurrentTick = raws[2].(*big.Int)
}

func (p *kyberElasticProtocol) PreflightCalls() []*multicall.ContractCall {
	return []*multicall.ContractCall{multicall.NewContract(p.Address(), p.Abi).Call("getPoolState")}
}

func (p *kyberElasticProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *kyberElasticProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO gas price
	pool := state.NewPool(p.token0, p.token1, p.fee)
	var targetBalance *big.Int
	if from.SortsBefore(to) {
		targetBalance = state.Balance1
	} else {
		targetBalance = state.Balance0
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, err := pool.GetOutputAmount(from, input, nil)
		if err != nil {
			return nil, nil, err
		}
		if output.Cmp(targetBalance) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *kyberElasticProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, _ := b.SingleAndDirectRoute()
	amount := constants.BigOne
	exactOuput := args.NextRequireExactInput()
	if exactOuput {
		amount = new(big.Int).Neg(args.Output)
	} else if b.FirstInRoute {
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

	call, bias := b.KyberElasticCall(p.Address(), from, to, p.fee, amount, receiver, 0)
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}

func (p *kyberElasticProtocol) Identifier() string {
	return p.Factory().(*KyberElasticProtocolFactory).identifier(p.token0, p.token1, p.fee)
}

func (p *kyberElasticProtocol) processLog(s *elasticState, log *types.Log, header *types.Header) (*elasticState, error) {
	switch log.Topics[0] {
	case abis.Erc20Abi.Events["Transfer"].ID:
		event := new(erc20.ERC20Transfer)
		if err := state.Unpack(event, "Transfer", abis.Erc20Abi, log); err != nil {
			return nil, err
		}
		if event.From == constants.ZeroAddress {
			return &elasticState{
				SqrtP:             s.SqrtP,
				CurrentTick:       s.CurrentTick,
				BaseLiquidity:     s.BaseLiquidity,
				ReinvestLiquidity: s.ReinvestLiquidity,
				TickDistance:      s.TickDistance,
				Ticks:             s.Ticks,
				Balance0:          s.Balance0,
				Balance1:          s.Balance1,
				TotalSupply:       new(big.Int).Add(s.TotalSupply, event.Value),
			}, nil
		}
		return nil, nil
	case p.Abi.Events["Mint"].ID:
		event := new(kyber.KyberElasticPoolMint)
		if err := state.Unpack(event, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMint(event)
	case p.Abi.Events["Burn"].ID:
		event := new(kyber.KyberElasticPoolBurn)
		if err := state.Unpack(event, "Burn", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurn(event)
	case p.Abi.Events["BurnRTokens"].ID:
		event := new(kyber.KyberElasticPoolBurnRTokens)
		if err := state.Unpack(event, "BurnRTokens", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurnRTokens(event)
	case p.Abi.Events["Swap"].ID:
		event := new(kyber.KyberElasticPoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event)
	default:
		return nil, nil
	}
}
