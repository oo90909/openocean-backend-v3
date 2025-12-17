package uniswap

import (
	"math/big"
	"strings"
	"time"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var routerABI, _ = abi.JSON(strings.NewReader(`[
  {
    "type": "function",
    "name": "exactInputSellAEROSTRAT",
    "stateMutability": "nonpayable",
    "inputs": [
      {
        "name": "params",
        "type": "tuple",
        "components": [
          {
            "name": "tokenIn",
            "type": "address"
          },
          {
            "name": "tokenOut",
            "type": "address"
          },
          {
            "name": "tickSpacing",
            "type": "int24"
          },
          {
            "name": "recipient",
            "type": "address"
          },
          {
            "name": "deadline",
            "type": "uint256"
          },
          {
            "name": "amountIn",
            "type": "uint256"
          },
          {
            "name": "amountOutMinimum",
            "type": "uint256"
          },
          {
            "name": "sqrtPriceLimitX96",
            "type": "uint160"
          }
        ]
      }
    ],
    "outputs": [
      {
        "name": "amountOut",
        "type": "uint256"
      }
    ]
  }
]`))

var (
	ROUTER_AEROSTRAT       = common.HexToAddress("0x429aC0b9C4690D6074330b7c8ab45520a87fdfaf")
	AEROSTRAT_POOL         = common.HexToAddress("0x95180496aDAbC8380fca36EC81BAE131CA97cD3b")
	BASE_AERODROMECL_TOKEN = common.HexToAddress("0x1a85b97f8b0e1cee4d5500e093f5970a2aeb3fb8")
)

type ExactInputSingleParams struct {
	TokenIn           common.Address
	TokenOut          common.Address
	TickSpacing       *big.Int
	Recipient         common.Address
	Deadline          *big.Int
	AmountIn          *big.Int
	AmountOutMinimum  *big.Int
	SqrtPriceLimitX96 *big.Int
}

type aeroV3Protocol struct {
	*uniswapV3Protocol
}

func (p *aeroV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	if from.Address() == BASE_AERODROMECL_TOKEN {
		amount := constants.BigOne
		if b.FirstInRoute {
			amount = b.EffectiveInput()
		}
		data, _ := routerABI.Pack("exactInputSellAEROSTRAT", ExactInputSingleParams{
			TokenIn:           from.Address(),
			TokenOut:          to.Address(),
			TickSpacing:       big.NewInt(int64(p.tickSpacing)),
			Recipient:         receiver,
			Deadline:          big.NewInt(int64(time.Now().Add(300 * time.Second).Unix())),
			AmountIn:          amount,
			AmountOutMinimum:  constants.BigZero,
			SqrtPriceLimitX96: constants.BigZero,
		})
		call := b.BuildCallWithTarget(data, ROUTER_AEROSTRAT)
		approve, approveBias := b.SafeApproveCall(from, ROUTER_AEROSTRAT, amount)
		bias := big.NewInt(4 + 32*5)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		amount := constants.BigOne
		exactOuput := args.NextRequireExactInput()
		if exactOuput {
			amount = new(big.Int).Neg(args.Output)
		} else if b.FirstInRoute {
			amount = b.EffectiveInput()
		}
		call, bias := b.UniswapV3Call(p.Address(), from, to, p.fee, amount, receiver, int(p.config.Variant))
		if exactOuput || b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
