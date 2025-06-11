package pendle

import (
	"math/big"
	"strings"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/pendle"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var ytAbi, _ = abi.JSON(strings.NewReader(`[
	{
		"inputs": [],
		"name": "getRate",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},{
		"inputs": [],
		"name": "getNavPerShare",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},{
		"inputs": [],
		"name": "totalAssets",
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
		"name": "totalSupply",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},{
		"inputs": [],
		"name": "nav",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	},{
		"inputs": [],
		"name": "lastRate",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	}]`))

var (
	MINIMUM_AMOUNT = big.NewInt(100)
)

type jackState struct {
	ExchangeRate  *big.Int `json:"er"`
	Nav           *big.Int `json:"nav"`
	YTTotalAssets *big.Int `json:"yt_total_assets"`
	YTTotalSupply *big.Int `json:"yt_total_supply"`
	PTNav         *big.Int `json:"pt_nav"`
	BaseNav       *big.Int `json:"b_nav"`
}

type jackProtocol struct {
	protocol.BaseStatefulProtocol[jackState]

	router       common.Address
	rateProvider common.Address
	base         token.Token
	pt           token.Token
	yt           token.Token
	groupKey     pendle.DTokenRegistryGroupCore
	version      uint8
}

func (p *jackProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &jackState{
		ExchangeRate:  raws[0].(*big.Int),
		Nav:           raws[1].(*big.Int),
		YTTotalAssets: raws[2].(*big.Int),
		YTTotalSupply: raws[3].(*big.Int),
		PTNav:         raws[4].(*big.Int),
		BaseNav:       raws[5].(*big.Int),
	}
	return s
}

func (p *jackProtocol) Calls() []*multicall.ContractCall {
	rpC := multicall.NewContract(p.rateProvider, &ytAbi)
	ytC := multicall.NewContract(p.yt.Address(), &ytAbi)
	ptC := multicall.NewContract(p.pt.Address(), &ytAbi)
	baseC := multicall.NewContract(p.groupKey.BaseToken, &ytAbi)
	return []*multicall.ContractCall{
		rpC.Call("getRate"),
		ytC.Call("getNavPerShare"),
		ytC.Call("totalAssets"),
		ytC.Call("totalSupply"),
		ptC.Call("nav"),
		baseC.Call("lastRate"),
	}
}

func (p *jackProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.pt.Equals(t)
}

func (p *jackProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 880_000)
	fromDecimals := from.Decimals()
	toDecimals := to.Decimals()
	//ytFrom := from.Equals(p.yt)
	ytTo := to.Equals(p.yt)
	base := from.Equals(p.base)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		if MINIMUM_AMOUNT.Cmp(input) >= 0 {
			output = constants.BigZero
		} else {
			output = output.Mul(output, constants.BigPows[toDecimals]).Div(output, constants.BigPows[fromDecimals])
		}
		if base {
			if ytTo {
				if p.version == 2 {
					output = output.Mul(output, state.ExchangeRate).Div(output, state.Nav)
				} else {
					output = output.Mul(output, state.ExchangeRate).Div(output, constants.BigPows[18])
					output = output.Mul(output, state.YTTotalSupply).Div(output, new(big.Int).Add(state.YTTotalAssets, constants.BigOne))
				}
			} else {
				if p.version == 2 {
					output = output.Mul(output, state.ExchangeRate).Div(output, state.PTNav)
				} else {
					output = output.Mul(output, state.ExchangeRate).Div(output, constants.BigPows[18])
				}
			}

		} else {
			// if ytFrom {
			// 	if p.version == 2 {
			// 		output = output.Mul(output, state.Nav).Div(output, state.ExchangeRate)
			// 	} else {
			// 		output = output.Mul(output, constants.BigPows[18]).Div(output, state.ExchangeRate)
			// 		output = output.Mul(output, new(big.Int).Add(state.YTTotalAssets, constants.BigOne)).Div(output, state.YTTotalSupply)
			// 	}
			// } else {
			// 	if p.version == 2 {
			// 		output = output.Mul(output, state.PTNav).Div(output, state.ExchangeRate)
			// 	} else {
			// 		output = output.Mul(output, constants.BigPows[18]).Div(output, state.ExchangeRate)
			// 	}

			// }
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *jackProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()

	var data []byte
	bias := big.NewInt(4 + 32*7)
	if from.Equals(p.base) {
		operationType := uint8(0)
		if p.yt.Equals(to) {
			operationType = 1
		}
		data, _ = p.Abi.Pack("mintToken",
			pendle.GroupKey{
				Core: p.groupKey,
			},
			pendle.DProtocolMintParams{
				OperationType: operationType,
				BaseIn:        amount,
				Slippage:      constants.BigZero,
				PaymentToken:  p.groupKey.YieldBearingToken, // yieldBearingToken
				HookData:      []byte{},
			},
		)
	} else {
		operationType := uint8(2)
		if p.yt.Equals(from) {
			operationType = 3
		}
		data, _ = p.Abi.Pack("redeemToken",
			pendle.GroupKey{
				Core: p.groupKey,
			},
			pendle.DProtocolRedeemParams{
				OperationType:     operationType,
				BaseOut:           amount, //amount
				Slippage:          constants.BigZero,
				DesiredCollateral: p.groupKey.YieldBearingToken, // yieldBearingToken
				HookData:          []byte{},
			},
		)
	}

	call := b.BuildCallWithTarget(data, p.router)

	approve, approveBias := b.SafeApproveCall(from, p.router, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
