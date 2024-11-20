package mento

import (
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/mento"
	"backend.v3/abis/generated/openocean"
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

var brokerAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "constant": false,
        "inputs": [
            {
                "internalType": "address",
                "name": "exchangeProvider",
                "type": "address"
            },
            {
                "internalType": "bytes32",
                "name": "exchangeId",
                "type": "bytes32"
            },
            {
                "internalType": "address",
                "name": "tokenIn",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "tokenOut",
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
            }
        ],
        "name": "swapIn",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "amountOut",
                "type": "uint256"
            }
        ],
        "payable": false,
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

var reserveAbi, _ = abi.JSON(strings.NewReader(`[{
	"constant": true,
	"inputs": [
		{
			"internalType": "address",
			"name": "token",
			"type": "address"
		}
	],
	"name": "isStableAsset",
	"outputs": [
		{
			"internalType": "bool",
			"name": "",
			"type": "bool"
		}
	],
	"payable": false,
	"stateMutability": "view",
	"type": "function"
}]`))

type mentoProtocol struct {
	protocol.BaseStatefulProtocol[mentoState]

	exchangeId common.Hash
	token0     token.Token
	token1     token.Token
	config     mento.IBiPoolManagerPoolConfig
}

func (p *mentoProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	var pool mento.IBiPoolManagerPoolExchange
	abi.ConvertType(raws[0], &pool)
	return &mentoState{
		Bucket0:          pool.Bucket0,
		Bucket1:          pool.Bucket1,
		PricingModule:    pool.PricingModule,
		LastBucketUpdate: pool.LastBucketUpdate,
		ReportExpired:    raws[1].([]any)[0].(bool),
		NumRates:         raws[2].(*big.Int),
		MedianTimestamp:  raws[3].(*big.Int),
		MedianRate:       []*big.Int{raws[4].([]any)[0].(*big.Int), raws[4].([]any)[1].(*big.Int)},
		config:           p.config,
		Balance0:         raws[5].(*big.Int),
		Balance1:         raws[6].(*big.Int),
		StableAsset0:     raws[7].(bool),
		StableAsset1:     raws[8].(bool),
	}
}

func (p *mentoProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	oracles := multicall.NewContract(p.Factory().(*MentoProtocolFactory).oracles, abis.Get(mento.SortedOraclesABI))
	reserve := multicall.NewContract(p.Factory().(*MentoProtocolFactory).reserve, &reserveAbi) //reserveAbi
	return []*multicall.ContractCall{
		mc.Call("getPoolExchange", p.exchangeId),
		oracles.Call("isOldestReportExpired", p.config.ReferenceRateFeedID),
		oracles.Call("numRates", p.config.ReferenceRateFeedID),
		oracles.Call("medianTimestamp", p.config.ReferenceRateFeedID),
		oracles.Call("medianRate", p.config.ReferenceRateFeedID),
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Factory().(*MentoProtocolFactory).reserve),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Factory().(*MentoProtocolFactory).reserve),
		reserve.Call("isStableAsset", p.token0.Address()),
		reserve.Call("isStableAsset", p.token1.Address()),
	}
}

func (p *mentoProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *mentoProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 180_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, p.token1.Equals(from), input), gas, nil
	}
}

func (p *mentoProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	f := p.Factory().(*MentoProtocolFactory)
	data, _ := brokerAbi.Pack(
		"swapIn",
		f.Address,
		p.exchangeId,
		from.Address(),
		to.Address(),
		amount,
		constants.BigZero,
	)
	call := b.BuildCallWithTarget(data, f.broker)
	bias := big.NewInt(4 + 32*4)

	approve, approveBias := b.SafeApproveCall(from, f.broker, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *mentoProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		s := state.(*mentoState)
		s.config = p.config
	}
	return state, blockNumber, err
}
