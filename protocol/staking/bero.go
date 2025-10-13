package staking

import (
	"math/big"
	"strings"
	"time"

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

var beroAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "uint256",
                "name": "amountBase",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "minToken",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "expireTimestamp",
                "type": "uint256"
            },
            {
                "internalType": "address",
                "name": "toAccount",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "provider",
                "type": "address"
            }
        ],
        "name": "buy",
        "outputs": [
            {
                "internalType": "bool",
                "name": "",
                "type": "bool"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    },
	{
        "inputs": [
            {
                "internalType": "uint256",
                "name": "amountToken",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "minBase",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "expireTimestamp",
                "type": "uint256"
            },
            {
                "internalType": "address",
                "name": "toAccount",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "provider",
                "type": "address"
            }
        ],
        "name": "sell",
        "outputs": [
            {
                "internalType": "bool",
                "name": "",
                "type": "bool"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "mrrBASE",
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
        "name": "mrrTOKEN",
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
        "name": "mrvBASE",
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
        "name": "getMaxSell",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var (
	SWAP_FEE = big.NewInt(30)
	DIVISOR  = big.NewInt(10000)
)

type BeroProtocolFactory struct {
	protocol.BaseFactory

	base  token.Token
	token token.Token
	p     protocol.Protocol
}

func NewBeroProtocolFactory(ctx protocol.Context, name name.ProtocolName, base, token token.Token, address common.Address) protocol.Factory {
	f := &BeroProtocolFactory{base: base, token: token}
	f.EnsureBaseFactory(ctx, address, name)

	p := &beroProtocol{base: base, token: token}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, nil) // no subscription is required
	p.LogSubscriberConfig.PollingBlocks = f.Context().ChainId().BlocksInDuration(time.Minute)
	p.EnsureBaseProtocol(f, address)
	p.Abi = &beroAbi
	p.Flgs.Sendable = true
	f.p = p

	return f
}

func (f *BeroProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.base.Equals(from) && f.token.Equals(to)) || (f.token.Equals(from) && f.base.Equals(to)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

type beroState struct {
	MrvBASE  *big.Int `json:"vb"`
	MrrBASE  *big.Int `json:"rb"`
	MrrTOKEN *big.Int `json:"rt"`
	MaxSell  *big.Int `json:"ms"`
}

type beroProtocol struct {
	protocol.BaseStatefulProtocol[beroState]

	base  token.Token
	token token.Token
}

func (p *beroProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.token.Equals(t)
}

func (p *beroProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &beroState{
		MrvBASE:  raws[0].(*big.Int),
		MrrBASE:  raws[1].(*big.Int),
		MrrTOKEN: raws[2].(*big.Int),
		MaxSell:  raws[3].(*big.Int),
	}
}

func (p *beroProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("mrvBASE"),
		mc.Call("mrrBASE"),
		mc.Call("mrrTOKEN"),
		mc.Call("getMaxSell"),
	}
}

func (p *beroProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(230_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if from.Equals(p.base) {
			// buy
			feeBASE := new(big.Int).Mul(input, SWAP_FEE)
			feeBASE.Div(feeBASE, DIVISOR)
			newMrBASE := new(big.Int).Add(state.MrvBASE, state.MrrBASE)
			newMrBASE.Add(newMrBASE, input)
			newMrBASE.Sub(newMrBASE, feeBASE)
			numerator := new(big.Int).Mul(new(big.Int).Add(state.MrvBASE, state.MrrBASE), state.MrrTOKEN)
			newMrTOKEN := divUp(numerator, newMrBASE)
			outTOKEN := new(big.Int).Sub(state.MrrTOKEN, newMrTOKEN)
			return outTOKEN, gas, nil
		} else {
			// sell
			if input.Cmp(state.MaxSell) > 0 {
				return constants.BigZero, gas, nil
			}
			feeTOKEN := new(big.Int).Mul(input, SWAP_FEE)
			feeTOKEN.Div(feeTOKEN, DIVISOR)
			newMrTOKEN := new(big.Int).Add(state.MrrTOKEN, input)
			newMrTOKEN.Sub(newMrTOKEN, feeTOKEN)
			sumBase := new(big.Int).Add(state.MrvBASE, state.MrrBASE)
			numerator := new(big.Int).Mul(sumBase, state.MrrTOKEN)
			newMrBASE := divUp(numerator, newMrTOKEN)
			outBASE := new(big.Int).Sub(sumBase, newMrBASE)
			return outBASE, gas, nil
		}
	}
}

func (p *beroProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	bias := big.NewInt(4)
	method := "sell"
	if p.base.Equals(from) {
		method = "buy"
	}
	data, _ := beroAbi.Pack(method, amount, constants.BigZero, constants.Deadline, receiver, constants.ZeroAddress)

	call := b.BuildCallWithTarget(data, p.Address())
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func divUp(a, b *big.Int) *big.Int {
	if b.Sign() == 0 {
		panic("division by zero")
	}
	quotient := new(big.Int).Div(a, b)
	remainder := new(big.Int).Mod(a, b)
	if remainder.Sign() > 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	return quotient
}
