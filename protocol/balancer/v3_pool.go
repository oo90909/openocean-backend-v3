package balancer

import (
	"math/big"
	goslices "slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

var (
	minWrapAmount = big.NewInt(10000)
	minSwapAmount = big.NewInt(1000000)
)

type baseBalanceV3Protocol struct {
	vault    common.Address
	router   common.Address
	poolType PoolType
	tokens   []token.Token
	assets   []token.Token
	backends []protocol.Protocol
}

func (p *baseBalanceV3Protocol) erc4626Calls() []*multicall.ContractCall {
	calls := make([]*multicall.ContractCall, 0)
	abi := abis.Get(staking.WoethABI) // WOETH is a valid ERC4626 token
	for i, asset := range p.assets {
		if asset != nil {
			c := multicall.NewContract(p.tokens[i].Address(), abi)
			calls = append(calls, c.Call("totalSupply"), c.Call("totalAssets"))
		}
	}
	return calls
}

func (p *baseBalanceV3Protocol) erc4626States(raws []any) []*protocol.Erc4626State {
	states := make([]*protocol.Erc4626State, len(p.tokens))
	var idx int
	for i, asset := range p.assets {
		if asset != nil {
			var do uint8
			if p.tokens[i].Decimals() < asset.Decimals() {
				do = asset.Decimals() - p.tokens[i].Decimals()
			} else {
				do = p.tokens[i].Decimals() - asset.Decimals()
			}
			states[i] = &protocol.Erc4626State{
				TotalSupply:   raws[idx*2].(*big.Int),
				TotalAssets:   raws[idx*2+1].(*big.Int),
				DecimalOffset: do,
			}
			idx++
		}
	}
	return states
}

// implements state.NillableStateful
func (p *baseBalanceV3Protocol) NillableOnError(err error) bool {
	return true
}

func (p *baseBalanceV3Protocol) Supports(t token.Token) bool {
	if goslices.ContainsFunc(p.tokens, func(v token.Token) bool {
		return v.Equals(t)
	}) {
		return true
	} else if goslices.ContainsFunc(p.assets, func(v token.Token) bool {
		return t.Equals(v)
	}) {
		return true
	}
	return slices.Some(p.backends, func(i int, p protocol.Protocol) bool {
		return p.Supports(t)
	})
}

func (p *baseBalanceV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path balancer.IBatchRouterSwapPathExactAmountIn
	indices := p.indices(from, to)

	if indices.tokenI >= 0 {
		path.TokenIn = p.tokens[indices.tokenI].Address()
	} else if indices.assetI >= 0 {
		path.TokenIn = p.assets[indices.assetI].Address()
	}

	var finished bool
	if indices.assetI >= 0 {
		path.Steps = append(path.Steps, balancer.IBatchRouterSwapPathStep{
			Pool:     p.tokens[indices.assetI].Address(),
			TokenOut: p.tokens[indices.assetI].Address(),
			IsBuffer: true,
		})
		finished = indices.assetI == indices.tokenJ
	} else if indices.tokenI >= 0 && indices.assetJ == indices.tokenI {
		path.Steps = append(path.Steps, balancer.IBatchRouterSwapPathStep{
			Pool:     p.tokens[indices.tokenI].Address(),
			TokenOut: p.assets[indices.tokenI].Address(),
			IsBuffer: true,
		})
		finished = true
	}
	if !finished {
		path.Steps = append(path.Steps, balancer.IBatchRouterSwapPathStep{
			Pool:     common.HexToAddress(args.ProtocolId),
			TokenOut: p.tokens[indices.J()].Address(),
		})
		if indices.assetJ >= 0 {
			path.Steps = append(path.Steps, balancer.IBatchRouterSwapPathStep{
				Pool:     p.tokens[indices.assetJ].Address(),
				TokenOut: p.assets[indices.assetJ].Address(),
				IsBuffer: true,
			})
		}
	}

	path.ExactAmountIn = amount
	path.MinAmountOut = constants.BigZero

	swap, _ := v3RouterAbi.Pack(
		"swapExactIn",
		[]balancer.IBatchRouterSwapPathExactAmountIn{path},
		constants.Deadline,
		false,
		[]byte{},
	)
	call := b.BuildCallWithTarget(swap, p.router)
	bias := big.NewInt(4 + 32*8)

	approve, approveBias := b.Permit2ApproveCalls(from, p.router, amount)
	if b.FirstInRoute {
		b.Append(approve[0], approve[1], call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve[0], approve[1], call}, []*big.Int{approveBias[0], approveBias[1], bias})
	}
}

type v3Indices struct {
	tokenI int
	tokenJ int
	assetI int
	assetJ int
}

func (i *v3Indices) I() int {
	if i.tokenI < 0 {
		return i.assetI
	}
	return i.tokenI
}

func (i *v3Indices) J() int {
	if i.tokenJ < 0 {
		return i.assetJ
	}
	return i.tokenJ
}

func (i *v3Indices) wrap(amount *big.Int, states []*protocol.Erc4626State) (*big.Int, *big.Int, bool) {
	if amount.Cmp(minWrapAmount) < 0 {
		return constants.BigZero, constants.BigZero, true
	}
	state := states[i.assetI]
	output := state.Deposit(amount)
	if output.Cmp(minWrapAmount) < 0 {
		return constants.BigZero, constants.BigZero, true
	}
	return output, state.Gas(), i.assetI == i.tokenJ
}

func (i *v3Indices) unwrap(amount *big.Int, states []*protocol.Erc4626State) (*big.Int, *big.Int, bool) {
	if amount.Cmp(minWrapAmount) < 0 {
		return constants.BigZero, constants.BigZero, true
	}
	state := states[i.assetJ]
	output := state.Redeem(amount)
	if output.Cmp(minWrapAmount) < 0 {
		return constants.BigZero, constants.BigZero, true
	}
	return output, state.Gas(), i.assetJ == i.tokenI
}

func (i *v3Indices) wrapOrUnwrap(amount *big.Int, states []*protocol.Erc4626State, in bool) (*big.Int, *big.Int, bool) {
	if i.assetI < 0 && i.assetJ < 0 {
		return amount, constants.BigZero, false
	}
	if in {
		if i.assetI >= 0 {
			return i.wrap(amount, states)
		} else if i.tokenI >= 0 && i.assetJ == i.tokenI {
			return i.unwrap(amount, states)
		}
	} else {
		if i.assetJ >= 0 {
			return i.unwrap(amount, states)
		}
	}
	return amount, constants.BigZero, false
}

func (p *baseBalanceV3Protocol) indices(from, to token.Token) (indices v3Indices) {
	indices.tokenI = goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	indices.tokenJ = goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	indices.assetI = goslices.IndexFunc(p.assets, func(v token.Token) bool { return from.Equals(v) })
	indices.assetJ = goslices.IndexFunc(p.assets, func(v token.Token) bool { return to.Equals(v) })
	return
}

func (p *baseBalanceV3Protocol) compute(compute distribution.Compute, states []*protocol.Erc4626State, indices v3Indices) distribution.Compute {
	if len(states) == 0 {
		return nil
	}
	return func(i uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, gas, finished := indices.wrapOrUnwrap(input, states, true)
		if finished {
			return output, gas, nil
		}

		g := new(big.Int).Set(gas)
		var err error
		output, gas, err = compute(i, output)
		if err != nil || output.Sign() == 0 {
			return constants.BigZero, constants.BigZero, nil
		}
		g.Add(g, gas)

		output, gas, _ = indices.wrapOrUnwrap(output, states, false)
		g.Add(g, gas)
		return output, g, nil
	}
}
