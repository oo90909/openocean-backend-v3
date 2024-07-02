package syncswap

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/multicall"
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
