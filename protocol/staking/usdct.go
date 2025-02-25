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

var usdcTAbi, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [
      {
        "internalType": "uint256",
        "name": "amount",
        "type": "uint256"
      }
    ],
    "name": "deposit",
    "outputs": [],
    "stateMutability": "nonpayable",
    "type": "function"
  },
  {
    "inputs": [
      {
        "internalType": "uint256",
        "name": "amount",
        "type": "uint256"
      }
    ],
    "name": "withdraw",
    "outputs": [],
    "stateMutability": "nonpayable",
    "type": "function"
  },
  {
    "inputs": [
      {
        "internalType": "address",
        "name": "minter",
        "type": "address"
      }
    ],
    "name": "minterAllowance",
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

type UsdcTransmuterPhrotocolFactory struct {
	protocol.BaseFactory

	usdc  token.Token
	usdce token.Token
	p     *usdcTransmuterProtocol
}

func NewUsdcTransmuterProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, usdc, usdce token.Token) protocol.Factory {
	f := &UsdcTransmuterPhrotocolFactory{usdc: usdc, usdce: usdce}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Wrapping = true

	p := &usdcTransmuterProtocol{usdc: usdc, usdce: usdce}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, nil)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Slipless = true
	p.Abi = &usdcTAbi
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	f.p = p

	return f
}

func (f *UsdcTransmuterPhrotocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.usdc.Equals(to) && f.usdce.Equals(from)) || (f.usdc.Equals(from) && f.usdce.Equals(to)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

func (f *UsdcTransmuterPhrotocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.usdce.Equals(wrapper) {
		return f.usdc
	}
	return nil
}

type usdcTransmuterState struct {
	MinterAllowance *big.Int `json:"ma"`
	UsdcBalance     *big.Int `json:"ub"`
}

type usdcTransmuterProtocol struct {
	protocol.BaseStatefulProtocol[usdcTransmuterState]

	usdc  token.Token
	usdce token.Token
}

func (p *usdcTransmuterProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &usdcTransmuterState{
		MinterAllowance: raws[0].(*big.Int),
		UsdcBalance:     raws[1].(*big.Int),
	}
}

func (p *usdcTransmuterProtocol) Calls() []*multicall.ContractCall {
	return []*multicall.ContractCall{
		multicall.NewContract(p.usdce.Address(), p.Abi).Call("minterAllowance", p.Address()),
		multicall.NewContract(p.usdc.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *usdcTransmuterProtocol) Supports(t token.Token) bool {
	return p.usdc.Equals(t) || p.usdce.Equals(t)
}

func (p *usdcTransmuterProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(100_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		if p.usdc.Equals(to) {
			if output.Cmp(state.UsdcBalance) > 0 {
				output = constants.BigZero
			}
		} else {
			if output.Cmp(state.MinterAllowance) > 0 {
				output = constants.BigZero
			}
		}
		return output, gas, nil
	}
}

func (p *usdcTransmuterProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if p.usdc.Equals(from) {
		data, _ = usdcTAbi.Pack("deposit", amount)
	} else {
		data, _ = usdcTAbi.Pack("withdraw", amount)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
