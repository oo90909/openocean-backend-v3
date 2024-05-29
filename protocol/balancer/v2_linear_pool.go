package balancer

// import (
// 	"math/big"
// 	"slices"

// 	"backend.v3/abis"
// 	"backend.v3/distribution"
// 	"backend.v3/pkg/multicall"
// 	"backend.v3/protocol"
// 	"backend.v3/token"
// )

// type balancerV2LinearProtocol struct {
// 	baseBalanceV2Protocol
// 	protocol.BaseStatefulProtocol[v2LinearState]
// }

// func (p *balancerV2LinearProtocol) NormalizeState(raw any, blockNumber uint64) any {
// 	raws := raw.([]any)
// 	targets := raws[6].([]any)
// 	return &v2LinearState{
// 		BptIndex:     int(raws[0].(*big.Int).Int64()),
// 		MainIndex:    int(raws[1].(*big.Int).Int64()),
// 		WrapperIndex: int(raws[2].(*big.Int).Int64()),
// 		Balances:     raws[3].([]any)[1].([]*big.Int),
// 		Rates:        raws[4].([]*big.Int),
// 		SwapFee:      raws[5].(*big.Int),
// 		Targets:      []*big.Int{targets[0].(*big.Int), targets[1].(*big.Int)},
// 		Supply:       raws[7].(*big.Int),
// 	}
// }

// func (p *balancerV2LinearProtocol) Calls() []*multicall.ContractCall {
// 	vault := multicall.NewContract(p.vault, v2VaultAbi)
// 	mc := multicall.NewContract(p.Address(), p.Abi)
// 	return []*multicall.ContractCall{
// 		mc.Call("getBptIndex"),
// 		mc.Call("getMainIndex"),
// 		mc.Call("getWrappedIndex"),
// 		vault.Call("getPoolTokens", p.poolId),
// 		mc.Call("getScalingFactors"),
// 		mc.Call("getSwapFeePercentage"),
// 		mc.Call("getTargets"),
// 		multicall.NewContract(p.Address(), abis.Erc20Abi).Call("totalSupply"),
// 	}
// }

// func (p *balancerV2LinearProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
// 	state := p.State(blockNumber)
// 	if state == nil {
// 		return nil
// 	}

// 	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
// 	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
// 	gas := big.NewInt(130_000) // TODO gas price
// 	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
// 		return state.compute(i, j, input), gas, nil
// 	}
// }
