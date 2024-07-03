package syncswap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/syncswap"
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

type syncSwapAquaProtocol struct {
	protocol.BaseStatefulProtocol[syncSwapAquaState]

	token0 token.Token
	token1 token.Token
	fee    common.Address
}

func (p *syncSwapAquaProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	params := raws[1].([]any)
	state := &syncSwapAquaState{
		Reserve0:     reserves[0].(*big.Int),
		Reserve1:     reserves[1].(*big.Int),
		InitialA:     params[0].(uint32),
		FutureA:      params[1].(uint32),
		InitialGamma: params[2].(uint64),
		FutureGamma:  params[3].(uint64),
		InitialTime:  params[4].(uint32),
		FutureTime:   params[5].(uint32),
		PriceScale:   raws[2].(*big.Int),
		Invariant:    raws[3].(*big.Int),
	}
	state.Fees = make([]*aquaFee, 2)
	for i, raw := range raws[4:] {
		var fee syncswap.IFeeManagerV2FeeData
		abi.ConvertType(raw, &fee)
		state.Fees[i] = &aquaFee{
			Gamma:  fee.Gamma,
			MinFee: fee.MinFee,
			MaxFee: fee.MaxFee,
		}
	}
	return state
}

func (p *syncSwapAquaProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	fee := multicall.NewContract(p.fee, abis.Get(syncswap.FeeManagerABI))
	return []*multicall.ContractCall{
		mc.Call("getReserves"),
		mc.Call("poolParams"),
		mc.Call("priceScale"),
		mc.Call("invariantLast"),
		fee.Call("getSwapFeeData", p.Address(), constants.ZeroAddress, p.token0.Address(), p.token1.Address(), []byte{}),
		fee.Call("getSwapFeeData", p.Address(), constants.ZeroAddress, p.token1.Address(), p.token0.Address(), []byte{}),
	}
}

func (p *syncSwapAquaProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *syncSwapAquaProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *syncSwapAquaProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	_, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}
	receiver := p.Receiver(b, args)

	input := from.Address()
	if from.Native() {
		input = constants.ZeroAddress
	}
	arguments := abi.Arguments{
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.Uint8Type},
	}
	calldata, _ := arguments.Pack(input, receiver, uint8(2))
	data, _ := p.Abi.Pack("swap", calldata, b.Request.Caller, constants.ZeroAddress, []byte{})
	call := b.BuildCallWithTarget(data, p.Address())

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *syncSwapAquaProtocol) Identifier() string {
	return p.Factory().(*SyncSwapProtocolFactory).identifier(p.token0, p.token1)
}

func (p *syncSwapAquaProtocol) processLog(s *syncSwapAquaState, log *types.Log, header *types.Header) (*syncSwapAquaState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Sync"].ID:
		event := new(syncswap.SyncSwapAquaPoolSync)
		if err := state.Unpack(event, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.Reserve0 = event.Reserve0
		c.Reserve1 = event.Reserve1
		return c, nil
	case p.Abi.Events["UpdatePriceScale"].ID:
		event := new(syncswap.SyncSwapAquaPoolUpdatePriceScale)
		if err := state.Unpack(event, "UpdatePriceScale", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.PriceScale = event.NewPriceScale
		return c, nil
	case p.Abi.Events["UpdateInvariant"].ID:
		event := new(syncswap.SyncSwapAquaPoolUpdateInvariant)
		if err := state.Unpack(event, "UpdateInvariant", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.Invariant = event.NewInvariant
		return c, nil
	default:
		return nil, nil
	}
}
