package staking

import (
	"fmt"
	"math/big"
	"strings"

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
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var helperAbi, _ = abi.JSON(strings.NewReader(`[
    	{
		"inputs": [
			{
				"internalType": "contract IPSM",
				"name": "psm",
				"type": "address"
			},
			{
				"internalType": "address",
				"name": "receiver",
				"type": "address"
			},
			{
				"internalType": "uint256",
				"name": "amountDUSX",
				"type": "uint256"
			}
		],
		"name": "psmSwapDUSXForStable",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
	},
	{
		"inputs": [
			{
				"internalType": "contract IPSM",
				"name": "psm",
				"type": "address"
			},
			{
				"internalType": "address",
				"name": "receiver",
				"type": "address"
			},
			{
				"internalType": "uint256",
				"name": "amountStable",
				"type": "uint256"
			}
		],
		"name": "psmSwapStableForDUSX",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
	}
]`))

type DUSXPhrotocolFactory struct {
	protocol.BaseFactory

	oracle common.Address
	helper common.Address

	abi       *abi.ABI
	protocols map[string][]protocol.Protocol
}

func NewDUSXPhrotocolFactory(ctx protocol.Context, name name.ProtocolName, helper, oracle common.Address) *DUSXPhrotocolFactory {
	f := &DUSXPhrotocolFactory{
		abi:       abis.Get(staking.DusxABI),
		protocols: make(map[string][]protocol.Protocol),
		helper:    helper,
		oracle:    oracle,
	}
	f.EnsureBaseFactory(ctx, helper, name)
	return f
}

func (f *DUSXPhrotocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *DUSXPhrotocolFactory) Add(address common.Address, dusx, stable token.Token) *DUSXPhrotocolFactory {
	p := &dusxProtocol{dusx: dusx, stable: stable}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil) //log
	p.EnsureBaseProtocol(f, address)
	p.Abi = f.abi
	p.Flgs.Sendable = true
	f.add(p, []token.Token{dusx, stable})
	return f
}

func (f *DUSXPhrotocolFactory) add(p protocol.Protocol, tokens []token.Token) {
	for i := 0; i < len(tokens); i++ {
		for j := i + 1; j < len(tokens); j++ {
			token0 := tokens[i]
			token1 := tokens[j]
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
			ps, ok := f.protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0)
			}
			ps = append(ps, p)
			f.protocols[pair] = ps
		}
	}
}

type dusxState struct {
	DusxMinted      *big.Int `json:"dm"`
	DusxMintCap     *big.Int `json:"dmc"`
	StablePrecision *big.Int `json:"fp"`
	Price           *big.Int `json:"op"`
}

type dusxProtocol struct {
	protocol.BaseStatefulProtocol[dusxState]

	dusx   token.Token
	stable token.Token
}

func (p *dusxProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &dusxState{
		DusxMinted:      raws[0].(*big.Int),
		DusxMintCap:     raws[1].(*big.Int),
		StablePrecision: raws[2].(*big.Int),
		Price:           raws[3].(*big.Int),
	}
}

func (p *dusxProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	oraclec := multicall.NewContract(p.Factory().(*DUSXPhrotocolFactory).oracle, p.Abi)
	return []*multicall.ContractCall{
		mc.Call("dusxMinted"),
		mc.Call("dusxMintCap"),
		mc.Call("stablePrecision"),
		oraclec.Call("getPrice", p.stable.Address()),
	}
}

func (p *dusxProtocol) Supports(t token.Token) bool {
	return p.dusx.Equals(t) || p.stable.Equals(t)
}

func (p *dusxProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(1_110_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		if p.dusx.Equals(to) {
			p := constants.BigPows[18]
			if state.Price.Cmp(constants.BigPows[18]) < 0 {
				p = state.Price
			}
			output = output.Div(output.Mul(output, p), state.StablePrecision)
			if new(big.Int).Add(output, state.DusxMinted).Cmp(state.DusxMintCap) > 0 {
				output = constants.BigZero
			}
		} else {
			if state.DusxMinted.Cmp(output) < 0 {
				output = constants.BigZero
			} else {
				p := constants.BigPows[18]
				if state.Price.Cmp(constants.BigPows[18]) > 0 {
					p = state.Price
				}
				output = output.Div(output.Mul(output, state.StablePrecision), p)
			}
		}
		return output, gas, nil
	}
}

func (p *dusxProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	method := "psmSwapStableForDUSX"
	if p.dusx.Equals(from) {
		method = "psmSwapDUSXForStable"
	}
	data, _ := helperAbi.Pack(method, p.Address(), receiver, amount)
	call := b.BuildCallWithTarget(data, p.Factory().(*DUSXPhrotocolFactory).helper)

	if p.dusx.Equals(from) {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		bias := big.NewInt(4 + 32*2)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}

}
