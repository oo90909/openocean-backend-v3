package syncswap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

type syncSwapV2Protocol struct {
	syncSwapProtocol
}

func (p *syncSwapV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	state := &syncSwapState{
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Fees:     []*big.Int{raws[1].(*big.Int), raws[2].(*big.Int)},
	}
	if p.stable {
		state.Amp = new(big.Int).SetUint64(raws[3].(uint64))
	}
	return state
}

func (p *syncSwapV2Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("getReserves"),
		mc.Call("getSwapFee", constants.ZeroAddress, p.token0.Address(), p.token1.Address(), []byte{}),
		mc.Call("getSwapFee", constants.ZeroAddress, p.token1.Address(), p.token0.Address(), []byte{}),
	}
	if p.stable {
		calls = append(calls, mc.Call("getA"))
	}
	return calls
}

func (p *syncSwapV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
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
