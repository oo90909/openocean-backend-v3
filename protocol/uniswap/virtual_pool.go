package uniswap

import (
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/core/types"
)

type virtualState struct {
	Trading  bool     `json:"t"`
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
	K        *big.Int `json:"k"`
	BuyTax   *big.Int `json:"bt"`
	SellTax  *big.Int `json:"st"`
}

func (s *virtualState) compute(input *big.Int, buy bool) (output *big.Int) {
	inReserve, outReserve := s.Reserve0, s.Reserve1
	if buy {
		inReserve, outReserve = outReserve, inReserve

		fee := new(big.Int).Mul(s.BuyTax, input)
		input = new(big.Int).Sub(input, fee.Quo(fee, big.NewInt(100)))
	}
	output = new(big.Int).Add(inReserve, input)
	output = output.Quo(s.K, output).Sub(outReserve, output)
	if !buy {
		fee := new(big.Int).Mul(s.SellTax, output)
		output = output.Sub(output, fee.Quo(fee, big.NewInt(100)))
	}

	return
}

type virtualProtocol struct {
	protocol.BaseStatefulProtocol[virtualState]

	base  token.Token
	asset token.Token
}

func (p *virtualProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[1].([]any)
	reserve0, reserve1 := reserves[0].(*big.Int), reserves[1].(*big.Int)
	return &virtualState{
		Trading:  raws[0].([]any)[11].(bool),
		Reserve0: reserve0,
		Reserve1: reserve1,
		K:        raws[2].(*big.Int),
		BuyTax:   raws[3].(*big.Int),
		SellTax:  raws[4].(*big.Int),
	}
}

func (p *virtualProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	b := multicall.NewContract(p.Factory().(*VirtualProtocolFactory).bonding, virtualMixedAbi)
	f := multicall.NewContract(p.Factory().(*VirtualProtocolFactory).Address, virtualMixedAbi)
	return []*multicall.ContractCall{
		b.Call("tokenInfo", p.base.Address()),
		mc.Call("getReserves0"),
		mc.Call("kLast"),
		f.Call("buyTax"),
		f.Call("sellTax"),
	}
}

func (p *virtualProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.asset.Equals(t)
}

func (p *virtualProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || !state.Trading {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 210_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, from.Equals(p.asset)), gas, nil
	}
}

func (p *virtualProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if from.Equals(p.asset) {
		data, _ = virtualMixedAbi.Pack("buy0", amount, to.Address(), constants.BigZero, constants.Deadline)
	} else {
		data, _ = virtualMixedAbi.Pack("sell0", amount, from.Address(), constants.BigZero, constants.Deadline)
	}
	call := b.BuildCallWithTarget(data, p.Factory().(*VirtualProtocolFactory).bonding)
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Factory().(*VirtualProtocolFactory).router, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, b.Distribution())
	}
}

func (p *virtualProtocol) Identifier() string {
	token0 := p.base
	token1 := p.asset
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	return p.Factory().(*VirtualProtocolFactory).identifier(token0, token1)
}

func (p *virtualProtocol) processLog(s *virtualState, log *types.Log, header *types.Header) (*virtualState, error) {
	if log.Address == p.Factory().(*VirtualProtocolFactory).bonding {
		if log.Topics[0] == virtualMixedAbi.Events["Graduated"].ID {
			event := new(uniswap.VirtualMixedGraduated)
			if err := state.Unpack(event, "Graduated", virtualMixedAbi, log); err != nil {
				return nil, err
			}
			if event.Token == p.base.Address() {
				return &virtualState{Trading: false}, nil
			}
		}
		return nil, nil
	}

	if log.Topics[0] == virtualMixedAbi.Events["Mint"].ID {
		event := new(uniswap.VirtualMixedMint)
		if err := state.Unpack(event, "Mint", virtualMixedAbi, log); err != nil {
			return nil, err
		}
		return &virtualState{
			Reserve0: event.Reserve0,
			Reserve1: event.Reserve1,
			K:        new(big.Int).Mul(event.Reserve0, event.Reserve1),
			BuyTax:   s.BuyTax,
			SellTax:  s.SellTax,
		}, nil
	}
	return nil, nil
}
