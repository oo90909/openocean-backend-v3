package mento

import (
	"math/big"
	"strings"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var routerV3ABI, _ = abi.JSON(strings.NewReader(`[
  {
		"inputs": [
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
				"components": [
					{
						"internalType": "address",
						"name": "from",
						"type": "address"
					},
					{
						"internalType": "address",
						"name": "to",
						"type": "address"
					},
					{
						"internalType": "address",
						"name": "factory",
						"type": "address"
					}
				],
				"internalType": "struct IRouter.Route[]",
				"name": "routes",
				"type": "tuple[]"
			},
			{
				"internalType": "address",
				"name": "to",
				"type": "address"
			},
			{
				"internalType": "uint256",
				"name": "deadline",
				"type": "uint256"
			}
		],
		"name": "swapExactTokensForTokens",
		"outputs": [
			{
				"internalType": "uint256[]",
				"name": "amounts",
				"type": "uint256[]"
			}
		],
		"stateMutability": "nonpayable",
		"type": "function"
	}
]`))

type mentoV3State struct {
	Reserve0        *big.Int `json:"rsv0"`
	Reserve1        *big.Int `json:"rsv1"`
	Reversed        bool     `json:"rev"`
	LpFee           *big.Int `json:"lfee,omitempty"`
	ProtocolFee     *big.Int `json:"pfee,omitempty"`
	RateNumerator   *big.Int `json:"rn3"`
	RateDenominator *big.Int `json:"rd3"`
}

type mentoV3Protocol struct {
	protocol.BaseStatefulProtocol[mentoV3State]

	router common.Address
	token0 token.Token
	token1 token.Token
}

func (p *mentoV3Protocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *mentoV3Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	rebalancingState := raws[5].([]any)
	return &mentoV3State{
		Reserve0:        raws[0].(*big.Int),
		Reserve1:        raws[1].(*big.Int),
		Reversed:        raws[2].(common.Address) == p.token1.Address(),
		LpFee:           raws[3].(*big.Int),
		ProtocolFee:     raws[4].(*big.Int),
		RateNumerator:   rebalancingState[0].(*big.Int),
		RateDenominator: rebalancingState[1].(*big.Int),
	}
}

func (p *mentoV3Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("reserve0"),
		mc.Call("reserve1"),
		mc.Call("token0"),
		mc.Call("lpFee"),
		mc.Call("protocolFee"),
		mc.Call("getRebalancingState"),
	}
}

func (p *mentoV3Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Sign() <= 0 || state.Reserve1.Sign() <= 0 {
		return nil
	}
	numerator, denominator := state.RateNumerator, state.RateDenominator
	inReserve, outReserve := state.Reserve0, state.Reserve1

	if from.Equals(p.token0) == state.Reversed {
		inReserve, outReserve = outReserve, inReserve
	}
	if from.Equals(p.token1) {
		numerator, denominator = denominator, numerator
	}
	gas := gasstation.GetOrDefault(p, 290_000)
	fd := big.NewInt(10000)
	fn := new(big.Int).Add(state.LpFee, state.ProtocolFee)
	toDecimals := to.Decimals()
	fromDecimals := from.Decimals()
	feeFactor := new(big.Int).Sub(fd, fn)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(constants.MaxUint112) > 0 {
			return constants.BigZero, gas, nil
		}
		inAmountWithFee := new(big.Int).Mul(input, feeFactor)
		num := new(big.Int).Mul(inAmountWithFee, numerator)
		num.Mul(num, constants.BigPows[toDecimals])
		den := new(big.Int).Mul(denominator, constants.BigPows[fromDecimals])
		den.Mul(den, fd)
		output := new(big.Int).Div(num, den)
		if output.Cmp(outReserve) > 0 {
			return constants.BigZero, gas, nil
		}
		return output, gas, nil
	}
}

func (p *mentoV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	routes := []Route{
		{
			From:    from.Address(),
			To:      to.Address(),
			Factory: p.Factory().(*MentoV3ProtocolFactory).Address,
		},
	}
	var path *routerV3Path
	if v, ok := args.PrevValues()["mentoPath"]; ok {
		path = v.(*routerV3Path)
		path.path = append(path.path, routes...)
	} else {
		path = &routerV3Path{
			from:         from,
			amount:       amount,
			distribution: b.Distribution(),
			path:         routes,
			firstInRoute: b.FirstInRoute,
		}
	}
	if len(args.Siblings) == 0 && len(args.Next) == 1 {
		if mento, ok := args.Next[0].(*mentoV3Protocol); ok && mento.router == p.router {
			args.Values()["mentoPath"] = path
			return
		}
	}
	receiver := p.Receiver(b, args)
	data, _ := routerV3ABI.Pack("swapExactTokensForTokens", path.amount, constants.BigZero, path.path, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.router)
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(path.from, p.router, path.amount)
	if path.firstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(path.from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, path.distribution)
	}
}

func (p *mentoV3Protocol) processLog(s *mentoV3State, log *types.Log, header *types.Header) (*mentoV3State, error) {
	switch log.Topics[0] {
	case p.Abi.Events["LPFeeUpdated"].ID:
		lpfee := new(uniswap.MentoPoolLPFeeUpdated)
		if err := state.Unpack(lpfee, "LPFeeUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &mentoV3State{
			Reserve0:        s.Reserve0,
			Reserve1:        s.Reserve1,
			Reversed:        s.Reversed,
			LpFee:           lpfee.NewFee,
			ProtocolFee:     s.ProtocolFee,
			RateNumerator:   s.RateNumerator,
			RateDenominator: s.RateDenominator,
		}, nil
	case p.Abi.Events["ProtocolFeeUpdated"].ID:
		feeP := new(uniswap.MentoPoolLPFeeUpdated)
		if err := state.Unpack(feeP, "ProtocolFeeUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &mentoV3State{
			Reserve0:        s.Reserve0,
			Reserve1:        s.Reserve1,
			Reversed:        s.Reversed,
			LpFee:           s.LpFee,
			ProtocolFee:     feeP.NewFee,
			RateNumerator:   s.RateNumerator,
			RateDenominator: s.RateDenominator,
		}, nil
	default:
		return nil, nil
	}
}

type Route struct {
	From    common.Address
	To      common.Address
	Factory common.Address
}
type routerV3Path struct {
	from         token.Token
	amount       *big.Int
	distribution trade.CallDistribution
	path         []Route
	firstInRoute bool
}
