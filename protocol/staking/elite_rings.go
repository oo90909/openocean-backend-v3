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

var eliteRingsManagerAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [],
        "name": "paused",
        "outputs": [
            {
                "internalType": "bool",
                "name": "",
                "type": "bool"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "mintingFeesToBurn",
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
        "name": "mintingFeesToDao",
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
        "name": "ID",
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

var veNFTAbi, _ = abi.JSON(strings.NewReader(`[
	{
        "inputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "name": "locked",
        "outputs": [
            {
                "internalType": "int128",
                "name": "amount",
                "type": "int128"
            },
            {
                "internalType": "uint256",
                "name": "end",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var elTokenAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "uint256",
                "name": "_samt",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_min",
                "type": "uint256"
            }
        ],
        "name": "zapSCT",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

type EliteRingsFactory struct {
	protocol.BaseFactory

	token   token.Token
	elToken token.Token
	w       protocol.Protocol
}

func NewEliteRingsFactory(ctx protocol.Context, name name.ProtocolName, address, mgr, ve common.Address, token, elToken token.Token) protocol.Factory {
	f := &EliteRingsFactory{token: token, elToken: elToken}
	f.EnsureBaseFactory(ctx, address, name)

	p := &eliteRingsProtocol{mgr: mgr, ve: ve, tokenId: constants.BigZero, token: token, elToken: elToken}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.Context().ChainId().BlocksInDuration(5 * time.Minute)
	p.EnsureBaseProtocol(f, address)
	p.Abi = &elTokenAbi
	p.Flgs.Sendable = true
	f.w = p
	return f
}

func (f *EliteRingsFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.token.Equals(from) && f.elToken.Equals(to) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

type eliteRingsState struct {
	Paused            bool     `json:"p"`
	TokenId           *big.Int `json:"ti"`
	MintingFeesToDao  *big.Int `json:"md"`
	MintingFeesToBurn *big.Int `json:"mb"`
	TotalSupply       *big.Int `json:"ts"`
	LockedAmt         *big.Int `json:"la"`
}

type eliteRingsProtocol struct {
	protocol.BaseStatefulProtocol[eliteRingsState]

	tokenId *big.Int
	mgr     common.Address
	ve      common.Address
	token   token.Token
	elToken token.Token
}

func (p *eliteRingsProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &eliteRingsState{
		Paused:            raws[0].(bool),
		TokenId:           raws[1].(*big.Int),
		MintingFeesToDao:  raws[2].(*big.Int),
		MintingFeesToBurn: raws[3].(*big.Int),
		TotalSupply:       raws[4].(*big.Int),
		LockedAmt:         raws[5].([]any)[0].(*big.Int),
	}
	if p.tokenId.Cmp(s.TokenId) != 0 {
		p.tokenId = s.TokenId
		s.Paused = true
	}
	return s
}

func (p *eliteRingsProtocol) Calls() []*multicall.ContractCall {
	mgr := multicall.NewContract(p.mgr, &eliteRingsManagerAbi)
	elt := multicall.NewContract(p.elToken.Address(), abis.Erc20Abi)
	ve := multicall.NewContract(p.ve, &veNFTAbi)
	return []*multicall.ContractCall{
		mgr.Call("paused"),
		mgr.Call("ID"),
		mgr.Call("mintingFeesToDao"),
		mgr.Call("mintingFeesToBurn"),
		elt.Call("totalSupply"),
		ve.Call("locked", p.tokenId),
	}
}

func (p *eliteRingsProtocol) Supports(t token.Token) bool {
	return p.token.Equals(t) || p.elToken.Equals(t)
}

func (p *eliteRingsProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	gas := big.NewInt(1_100_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		_base := state.LockedAmt
		_inc := input
		_ts := state.TotalSupply

		_amt := new(big.Int).Div(new(big.Int).Mul(_inc, _ts), _base)
		_md := new(big.Int).Div(new(big.Int).Mul(_amt, state.MintingFeesToDao), constants.BigPows[18])
		_mb := new(big.Int).Div(new(big.Int).Mul(_amt, state.MintingFeesToBurn), constants.BigPows[18])
		_amt = _amt.Sub(_amt, _md)
		output := _amt.Sub(_amt, _mb)
		return output, gas, nil
	}
}

func (p *eliteRingsProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("zapSCT", amount, constants.BigZero)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
