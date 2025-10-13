package staking

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
)

var (
	MIN_STAKE_AMOUNT   = constants.U256Pows[17]
	MIN_UNSTAKE_AMOUNT = constants.U256Pows[17]
	RATIO_DENOM        = constants.U256Pows[18]
)

type SpSeiWrapperFactory struct {
	protocol.BaseFactory

	asset   token.Token
	wrapper token.Token
	w       protocol.Protocol
}

func NewSpSeiWrapperFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, asset, wrapper token.Token) protocol.Factory {
	f := &SpSeiWrapperFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Wrapping = true

	w := &spSeiWrapper{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, nil)
	w.EnsureBaseProtocol(f, address)
	w.Abi = abis.Get(staking.SpSeiABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	f.w = w

	return f
}

func (f *SpSeiWrapperFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(to) && f.wrapper.Equals(from)) || (f.asset.Equals(from) && f.wrapper.Equals(to)) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

func (f *SpSeiWrapperFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.wrapper.Equals(wrapper) {
		return f.asset
	}
	return nil
}

type spSeiState struct {
	ExchangeRatio       *big.Int   `json:"er"`
	BufferBalance       *big.Int   `json:"bb"`
	TargetBufferBalance *big.Int   `json:"tbb"`
	BufferTiers         []*big.Int `json:"bts"`
	BufferTierFeeRatios []*big.Int `json:"btfrs"`
}

func (s *spSeiState) stake(amount *big.Int) *big.Int {
	inAmount := uint256.MustFromBig(amount)
	if inAmount.Lt(MIN_STAKE_AMOUNT) {
		return constants.BigZero
	}
	currentExchangeRatio := uint256.MustFromBig(s.ExchangeRatio)
	lstAmount := new(uint256.Int).Div(new(uint256.Int).Mul(currentExchangeRatio, inAmount), RATIO_DENOM)
	return lstAmount.ToBig()
}

func (s *spSeiState) instantUnstake(amount *big.Int) *big.Int {
	inAmount := uint256.MustFromBig(amount)
	currentExchangeRatio := uint256.MustFromBig(s.ExchangeRatio)
	unstakeAmount := new(uint256.Int).Div(new(uint256.Int).Mul(inAmount, RATIO_DENOM), currentExchangeRatio)
	if unstakeAmount.Lt(MIN_UNSTAKE_AMOUNT) {
		return constants.BigZero
	}
	success, fee := s.getFeeWithBuffer(unstakeAmount)
	if !success {
		return constants.BigZero
	}
	return new(uint256.Int).Sub(unstakeAmount, fee).ToBig()
}

func (s *spSeiState) getFeeWithBuffer(withdrawAmount *uint256.Int) (bool, *uint256.Int) {
	fee := new(uint256.Int).SetUint64(0)
	remain := withdrawAmount
	newBufferBalance := uint256.MustFromBig(s.BufferBalance)
	targetBufferBalance := uint256.MustFromBig(s.TargetBufferBalance)
	for i := range s.BufferTiers {
		bufferTier := uint256.MustFromBig(s.BufferTiers[i])
		bufferTierFeeRatio := uint256.MustFromBig(s.BufferTierFeeRatios[i])
		tierThreshold := new(uint256.Int).Div(new(uint256.Int).Mul(targetBufferBalance, bufferTier), RATIO_DENOM)
		if newBufferBalance.Gt(tierThreshold) {
			availableAmount := new(uint256.Int).Sub(newBufferBalance, tierThreshold)
			var takeAmount *uint256.Int
			if remain.Gt(availableAmount) {
				takeAmount = availableAmount
			} else {
				takeAmount = remain
			}
			fee = fee.Add(fee, new(uint256.Int).Div(new(uint256.Int).Mul(takeAmount, bufferTierFeeRatio), RATIO_DENOM))
			remain = new(uint256.Int).Sub(remain, takeAmount)
			newBufferBalance = new(uint256.Int).Sub(newBufferBalance, takeAmount)
		}
		if remain.IsZero() {
			break
		}
	}
	return remain.IsZero(), fee
}

type spSeiWrapper struct {
	protocol.BaseStatefulProtocol[spSeiState]

	asset   token.Token
	wrapper token.Token
}

func (p *spSeiWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &spSeiState{
		ExchangeRatio:       raws[0].(*big.Int),
		BufferBalance:       raws[1].(*big.Int),
		TargetBufferBalance: raws[2].(*big.Int),
		BufferTiers:         raws[3].([]any)[0].([]*big.Int),
		BufferTierFeeRatios: raws[3].([]any)[1].([]*big.Int),
	}
}

func (p *spSeiWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getExchangeRatio"),
		mc.Call("bufferBalance"),
		mc.Call("targetBufferBalance"),
		mc.Call("getTiers"),
	}
}

func (p *spSeiWrapper) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *spSeiWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(620_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.asset.Equals(from) {
			output = state.stake(input)
		} else {
			output = state.instantUnstake(input)
		}
		return output, gas, nil
	}
}

func (p *spSeiWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	if p.asset.Equals(from) {
		data, _ := p.Abi.Pack("stake", false)
		call := b.BuildCallWithTargetAndValue(data, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		data, _ := p.Abi.Pack("instantUnstake", amount)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
