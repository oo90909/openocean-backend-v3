package ankr

import (
	"math/big"
	"strings"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var stakeAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [],
        "name": "ratio",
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

type ankrStakingProtocol struct {
	protocol.BaseStatefulProtocol[ankrStakingState]

	stake token.Token
}

func (p *ankrStakingProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &ankrStakingState{
		Ratio:             raws[0].(*big.Int),
		MinStake:          raws[1].(*big.Int),
		MinUnstack:        raws[2].(*big.Int),
		FlashUnstakeFee:   raws[3].(*big.Int),
		FlashPoolCapacity: raws[4].(*big.Int),
	}
}

func (p *ankrStakingProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		multicall.NewContract(p.stake.Address(), &stakeAbi).Call("ratio"),
		mc.Call("getMinStake"),
		mc.Call("getMinUnstake"),
		mc.Call("getFlashUnstakeFee"),
		mc.Call("getFlashPoolCapacity"),
	}
}

func (p *ankrStakingProtocol) Supports(t token.Token) bool {
	return p.stake.Equals(t) || t.Native()
}

func (p *ankrStakingProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	var gas *big.Int
	if from.Native() {
		gas = big.NewInt(160_000)
	} else {
		gas = big.NewInt(100_000)
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if from.Native() {
			return state.stake(input), gas, nil
		}
		return state.unstake(input), gas, nil
	}
}

func (p *ankrStakingProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	if from.Native() {
		data, _ := p.Abi.Pack("stakeCerts")
		call := b.BuildCallWithTargetAndValue(data, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		receiver := b.Request.Caller
		singleRoute, _ := b.SingleAndDirectRoute()
		sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
		if singleRoute && sendable && args.Next == nil {
			receiver = b.Receiver()
			if b.Distribution().Single() {
				// last protocol in the current phase
				b.Settled()
			}
		}

		data, _ := p.Abi.Pack("swap", amount, receiver)
		call := b.BuildCallWithTarget(data, p.Address())
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(call, approve)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, big.NewInt(4)})
		}
	}
}
