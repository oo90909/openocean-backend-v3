package staking

import (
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
	"github.com/ethereum/go-ethereum/core/types"
)

var honeyAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "asset",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "amount",
                "type": "uint256"
            },
            {
                "internalType": "address",
                "name": "receiver",
                "type": "address"
            },
            {
                "internalType": "bool",
                "name": "expectBasketMode",
                "type": "bool"
            }
        ],
        "name": "mint",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "honeyToMint",
                "type": "uint256"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    },
	{
        "inputs": [
            {
                "internalType": "address",
                "name": "asset",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "honeyAmount",
                "type": "uint256"
            },
            {
                "internalType": "address",
                "name": "receiver",
                "type": "address"
            },
            {
                "internalType": "bool",
                "name": "expectBasketMode",
                "type": "bool"
            }
        ],
        "name": "redeem",
        "outputs": [
            {
                "internalType": "uint256[]",
                "name": "redeemed",
                "type": "uint256[]"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

type HoneyProtocolFactory struct {
	//*OethWrapperFactory
	protocol.BaseFactory

	asset   token.Token
	wrapper token.Token
	w       protocol.Protocol
}

func NewHoneyProtocolFactory(ctx protocol.Context, name name.ProtocolName, asset, wrapper token.Token, address common.Address) protocol.Factory {
	f := &HoneyProtocolFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Wrapping = true

	w := &honeyProtocol{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, w.processLog)
	w.EnsureBaseProtocol(f, address)
	w.Abi = abis.Get(staking.HoneyFactoryABI)
	w.Flgs.Sendable = true
	f.w = w

	return f
}

func (f *HoneyProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.wrapper.Equals(wrapper) {
		return f.asset
	}
	return nil
}

func (f *HoneyProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.asset.Equals(from) && f.wrapper.Equals(to)) || (f.wrapper.Equals(from) && f.asset.Equals(to)) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

type honeyState struct {
	Paused             bool           `json:"pa"`
	Vaults             common.Address `json:"v"`
	BadCollateralAsset bool           `json:"bca"`
	Pegged             bool           `json:"pe"`
}

type honeyProtocol struct {
	protocol.BaseStatefulProtocol[honeyState]

	asset   token.Token
	wrapper token.Token
}

func (p *honeyProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *honeyProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &honeyState{
		Paused:             raws[0].(bool),
		Vaults:             raws[1].(common.Address),
		BadCollateralAsset: raws[2].(bool),
		Pegged:             raws[3].(bool),
	}
}

func (p *honeyProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("paused"),
		mc.Call("vaults", p.asset.Address()),
		mc.Call("isBadCollateralAsset", p.asset.Address()),
		mc.Call("isPegged", p.asset.Address()),
	}
}

func (p *honeyProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Paused || state.Vaults == constants.ZeroAddress || state.BadCollateralAsset || !state.Pegged {
		return nil
	}
	gas := big.NewInt(220_000)
	fromDecimals := from.Decimals()
	toDecimals := to.Decimals()

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		output = output.Mul(output, constants.BigPows[toDecimals]).Div(output, constants.BigPows[fromDecimals])
		if p.wrapper.Equals(from) {
			q := new(big.Int).Quo(output, constants.FeeDenominator)
			q = q.Mul(q, big.NewInt(5))
			output = output.Sub(output, q)
		}
		return output, gas, nil
	}
}

func (p *honeyProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	bias := big.NewInt(4 + 32)
	if p.asset.Equals(from) {
		data, _ := honeyAbi.Pack("mint", p.asset.Address(), amount, receiver, false)

		call := b.BuildCallWithTarget(data, p.Address())

		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		data, _ := honeyAbi.Pack("redeem", p.asset.Address(), amount, receiver, false)

		call := b.BuildCallWithTarget(data, p.Address())
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (p *honeyProtocol) processLog(s *honeyState, log *types.Log, header *types.Header) (*honeyState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Paused"].ID:
		return s.onPaused()
	case p.Abi.Events["Unpaused"].ID:
		return s.onUnpaused()
	default:
		return nil, nil
	}
}

func (s *honeyState) onPaused() (*honeyState, error) {
	return &honeyState{
		Paused:             true,
		Vaults:             s.Vaults,
		BadCollateralAsset: s.BadCollateralAsset,
		Pegged:             s.Pegged,
	}, nil
}

func (s *honeyState) onUnpaused() (*honeyState, error) {
	return &honeyState{
		Paused:             false,
		Vaults:             s.Vaults,
		BadCollateralAsset: s.BadCollateralAsset,
		Pegged:             s.Pegged,
	}, nil
}
