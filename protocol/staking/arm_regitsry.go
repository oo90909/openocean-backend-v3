package staking

import (
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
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

var armAbi, _ = abi.JSON(strings.NewReader(`[
    	{
		"inputs": [
			{
				"internalType": "contract IERC20",
				"name": "inToken",
				"type": "address"
			},
			{
				"internalType": "contract IERC20",
				"name": "outToken",
				"type": "address"
			},
			{
				"internalType": "uint256",
				"name": "amountIn",
				"type": "uint256"
			},
			{
				"internalType": "uint256",
				"name": "amountOutMin",
				"type": "uint256"
			},
			{
				"internalType": "address",
				"name": "to",
				"type": "address"
			}
		],
		"name": "swapExactTokensForTokens",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
	},
		{
		"inputs": [
			{
				"internalType": "contract IERC20",
				"name": "inToken",
				"type": "address"
			},
			{
				"internalType": "contract IERC20",
				"name": "outToken",
				"type": "address"
			},
			{
				"internalType": "uint256",
				"name": "amountOut",
				"type": "uint256"
			},
			{
				"internalType": "uint256",
				"name": "amountInMax",
				"type": "uint256"
			},
			{
				"internalType": "address",
				"name": "to",
				"type": "address"
			}
		],
		"name": "swapTokensForExactTokens",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
	},
	{
		"inputs": [],
		"name": "traderate0",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},
	{
		"inputs": [],
		"name": "traderate1",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},
	{
        "inputs": [],
        "name": "withdrawsClaimed",
        "outputs": [
            {
                "internalType": "uint128",
                "name": "",
                "type": "uint128"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
    {
        "inputs": [],
        "name": "withdrawsQueued",
        "outputs": [
            {
                "internalType": "uint128",
                "name": "",
                "type": "uint128"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

type ArmRegistryFactory struct {
	protocol.BaseFactory

	token0  token.Token
	token1  token.Token
	version int
	w       protocol.Protocol
}

func NewArmRegistryFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, token0, token1 token.Token, version int) protocol.Factory {
	f := &ArmRegistryFactory{token0: token0, token1: token1, version: version}
	f.EnsureBaseFactory(ctx, pool, name)
	f.Flgs.Wrapping = true

	w := &armRegistry{token0: token0, token1: token1}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, nil)
	w.EnsureBaseProtocol(f, pool)
	w.Abi = &armAbi
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = w

	return f
}

func (f *ArmRegistryFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.token0.Equals(from) && f.token1.Equals(to) || (f.token0.Equals(to) && f.token1.Equals(from) && f.version == 1) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

func (f *ArmRegistryFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.token0.Equals(wrapper) {
		return f.token1
	}
	return nil
}

type armRegistryState struct {
	Balance0         *big.Int `json:"b0"`
	Balance1         *big.Int `json:"b1"`
	Traderate0       *big.Int `json:"t0"`
	Traderate1       *big.Int `json:"t1"`
	WithdrawsQueued  *big.Int `json:"wq"`
	WithdrawsClaimed *big.Int `json:"wc"`
}

type armRegistry struct {
	protocol.BaseStatefulProtocol[armRegistryState]

	token0 token.Token
	token1 token.Token
}

func (p *armRegistry) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &armRegistryState{
		Balance0: raws[0].(*big.Int),
		Balance1: raws[1].(*big.Int),
	}
	if p.Factory().(*ArmRegistryFactory).version == 1 {
		s.Traderate0 = raws[2].(*big.Int)
		s.Traderate1 = raws[3].(*big.Int)
		s.WithdrawsQueued = raws[4].(*big.Int)
		s.WithdrawsClaimed = raws[5].(*big.Int)
	}
	return s
}

func (p *armRegistry) Calls() []*multicall.ContractCall {
	call := []*multicall.ContractCall{
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
	if p.Factory().(*ArmRegistryFactory).version == 1 {
		mc := multicall.NewContract(p.Address(), p.Abi)
		call = append(call, mc.Call("traderate0"))
		call = append(call, mc.Call("traderate1"))
		call = append(call, mc.Call("withdrawsQueued"))
		call = append(call, mc.Call("withdrawsClaimed"))
	}
	return call
}

func (p *armRegistry) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *armRegistry) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(80_000)
	version := p.Factory().(*ArmRegistryFactory).version
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output = constants.BigZero
		if version == 0 {
			if p.token0.Equals(from) && input.Cmp(state.Balance1) <= 0 {
				output = input
			}
		} else {
			price := state.Traderate0
			bal := state.Balance1
			var outstandingWithdrawals = constants.BigZero
			if p.token0.Equals(to) {
				price = state.Traderate1
				bal = state.Balance0
				if state.WithdrawsQueued != nil && state.WithdrawsClaimed != nil {
					outstandingWithdrawals = new(big.Int).Sub(state.WithdrawsQueued, state.WithdrawsClaimed)
				}
			}
			output = new(big.Int).Div(new(big.Int).Mul(input, price), constants.BigPows[36])
			if output.Cmp(bal) > 0 || (outstandingWithdrawals.Cmp(constants.BigZero) != 0 && (new(big.Int).Add(output, outstandingWithdrawals).Cmp(bal) > 0)) {
				output = constants.BigZero
			}
		}

		return output, gas, nil
	}
}

func (p *armRegistry) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	inToken := p.token0.Address()
	outToken := p.token1.Address()
	if p.Factory().(*ArmRegistryFactory).version == 1 && p.token0.Equals(to) {
		inToken = p.token1.Address()
		outToken = p.token0.Address()
	}
	data, _ := armAbi.Pack("swapExactTokensForTokens", inToken, outToken, amount, constants.BigZero, receiver)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
