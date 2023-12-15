package uniswap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/core/types"
)

type uniswapV3Protocol struct {
	protocol.BaseStatefulProtocol[uniswapV3State]

	token0 token.Token
	token1 token.Token
	fee    uint64
	config *V3Config
}

func (p *uniswapV3Protocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	normalizer := p.config.StatePoolNormalizer
	if normalizer == nil {
		normalizer = UniswapV3StatePoolNormalizer
	}
	return &uniswapV3State{
		Pool:     normalizer(rawArray[0]).Ensure(p.bitmapQueryRange()),
		Balance0: rawArray[1].(*big.Int),
		Balance1: rawArray[2].(*big.Int),
	}
}

func (p *uniswapV3Protocol) Calls() []*multicall.ContractCall {
	abi := p.config.StateMulticallAbi
	if abi == nil {
		abi = abis.Get(uniswap.V3StateMulticallABI)
	}
	mc := multicall.NewContract(p.config.StateMulticall, abi)
	return []*multicall.ContractCall{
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
}

func (p *uniswapV3Protocol) bitmapQueryRange() int16 {
	if p.fee <= 100 {
		return 20 // TODO smallest fee/tickSpacing
	} else if p.fee <= 500 {
		return 20
	}
	return 12 // should be adequate for large tickSpacing
}

func (p *uniswapV3Protocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV3Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO
	pool := state.Pool.NewPool(p.token0, p.token1, p.fee)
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
		if output.Cmp(targetBalance) >= 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *uniswapV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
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

	call, bias := b.UniswapV3Call(p.Address(), from, to, p.fee, amount, receiver, int(p.config.Variant))
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}

func (p *uniswapV3Protocol) Identifier() string {
	return p.Factory().(*UniswapV3ProtocolFactory).identifier(p.token0, p.token1, p.fee)
}

func (p *uniswapV3Protocol) processLog(s *uniswapV3State, log *types.Log, header *types.Header) (*uniswapV3State, error) {
	if log.Topics[0] == p.Abi.Events["Mint"].ID {
		event := new(uniswap.UniswapV3PoolMint)
		if err := state.Unpack(event, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMint(event)
	}

	if log.Topics[0] == p.Abi.Events["Burn"].ID {
		event := new(uniswap.UniswapV3PoolBurn)
		if err := state.Unpack(event, "Burn", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurn(event)
	}

	if log.Topics[0] == p.Abi.Events["Flash"].ID {
		event := new(uniswap.UniswapV3PoolFlash)
		if err := state.Unpack(event, "Flash", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFlash(event)
	}

	if log.Topics[0] == p.Abi.Events["Collect"].ID {
		event := new(uniswap.UniswapV3PoolCollect)
		if err := state.Unpack(event, "Collect", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollect(event)
	}

	if log.Topics[0] == p.Abi.Events["CollectProtocol"].ID {
		event := new(uniswap.UniswapV3PoolCollectProtocol)
		if err := state.Unpack(event, "CollectProtocol", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollectProtocol(event)
	}

	if log.Topics[0] == p.Abi.Events["Swap"].ID {
		event := new(uniswap.UniswapV3PoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event)
	}

	return nil, nil
}
