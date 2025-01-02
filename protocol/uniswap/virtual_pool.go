package uniswap

import (
	"math/big"

	"backend.v3/abis"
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
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type virtualState struct {
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
	Reversed bool     `json:"rev"`
	BuyTax   *big.Int `json:"buytax"`
	SellTax  *big.Int `json:"selltax"`
}

type virtualProtocol struct {
	protocol.BaseStatefulProtocol[virtualState]

	router common.Address
	token0 token.Token
	token1 token.Token
}

func (p *virtualProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	return &virtualState{
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Reversed: raws[1].(common.Address) == p.token1.Address(),
		BuyTax:   raws[2].(*big.Int),
		SellTax:  raws[3].(*big.Int),
	}
}

func (p *virtualProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	mfactory := multicall.NewContract(p.Factory().(*VirtualProtocolFactory).Address, abis.Get(uniswap.VirtualFFactoryABI))
	return []*multicall.ContractCall{
		mc.Call("getReserves"),
		mc.Call("tokenA"),
		mfactory.Call("buyTax"),
		mfactory.Call("sellTax"),
	}
}

func (p *virtualProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *virtualProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	inReserve, outReserve := state.Reserve0, state.Reserve1
	fn := state.SellTax
	if from.Equals(p.token0) == state.Reversed {
		inReserve, outReserve = outReserve, inReserve
	}
	if from.Equals(p.Factory().(*VirtualProtocolFactory).fixedToken) {
		fn = state.BuyTax
	}
	fd := big.NewInt(100)
	gas := gasstation.GetOrDefault(p, 210_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(constants.MaxUint112) > 0 {
			return constants.BigZero, gas, nil
		}
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))
		numerator := new(big.Int).Mul(inAmountWithFee, outReserve)
		denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd))
		output := new(big.Int).Div(numerator, denominator)
		return output, gas, nil
	}
}

func (p *virtualProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	var data []byte
	if from.Equals(p.Factory().(*VirtualProtocolFactory).fixedToken) {
		data, _ = virtuFRouteAbi.Pack("buy", amount, to.Address())
	} else {
		data, _ = virtuFRouteAbi.Pack("sell", amount, from.Address())
	}
	call := b.BuildCallWithTarget(data, p.router)
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Factory().(*VirtualProtocolFactory).approve, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, b.Distribution())
	}
}

func (p *virtualProtocol) Identifier() string {
	return p.Factory().(*VirtualProtocolFactory).identifier(p.token0, p.token1)
}

func (p *virtualProtocol) processLog(s *virtualState, log *types.Log, header *types.Header) (*virtualState, error) {
	if log.Topics[0] == p.Abi.Events["Mint"].ID {
		mint := new(uniswap.VirtualFPairMint)
		if err := state.Unpack(mint, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		return &virtualState{
			Reserve0: mint.Reserve0,
			Reserve1: mint.Reserve1,
			Reversed: s.Reversed,
			BuyTax:   s.BuyTax,
			SellTax:  s.SellTax,
		}, nil
	}
	return nil, nil
}
