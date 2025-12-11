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
	"github.com/holiman/uint256"
)

var renzoArbABI, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [],
    "name": "sweepBatchSize",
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
    "inputs": [
      {
        "internalType": "address",
        "name": "",
        "type": "address"
      }
    ],
    "name": "tokenTimeDiscountBasisPoints",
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
    "name": "bridgeFeeShare",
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
    "name": "getMintRate",
    "outputs": [
      {
        "internalType": "uint256",
        "name": "",
        "type": "uint256"
      },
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
  "inputs": [
    {
      "internalType": "contract IERC20",
      "name": "_token",
      "type": "address"
    },
    {
      "internalType": "uint256",
      "name": "_amountIn",
      "type": "uint256"
    },
    {
      "internalType": "uint256",
      "name": "_minOut",
      "type": "uint256"
    },
    {
      "internalType": "uint256",
      "name": "_deadline",
      "type": "uint256"
    }
  ],
  "name": "deposit",
  "outputs": [
    {
      "internalType": "uint256",
      "name": "",
      "type": "uint256"
    }
  ],
  "stateMutability": "nonpayable",
  "type": "function"
},
{
  "inputs": [
    {
      "internalType": "uint256",
      "name": "_minOut",
      "type": "uint256"
    },
    {
      "internalType": "uint256",
      "name": "_deadline",
      "type": "uint256"
    }
  ],
  "name": "depositETH",
  "outputs": [
    {
      "internalType": "uint256",
      "name": "",
      "type": "uint256"
    }
  ],
  "stateMutability": "payable",
  "type": "function"
}
]
`))

var oracleABI, _ = abi.JSON(strings.NewReader(`[
{
  "inputs": [],
  "name": "latestRoundData",
  "outputs": [
    {
      "internalType": "uint80",
      "name": "roundId",
      "type": "uint80"
    },
    {
      "internalType": "int256",
      "name": "answer",
      "type": "int256"
    },
    {
      "internalType": "uint256",
      "name": "startedAt",
      "type": "uint256"
    },
    {
      "internalType": "uint256",
      "name": "updatedAt",
      "type": "uint256"
    },
    {
      "internalType": "uint80",
      "name": "answeredInRound",
      "type": "uint80"
    }
  ],
  "stateMutability": "view",
  "type": "function"
}

]`))

type renzoArbProtocol struct {
	protocol.BaseStatefulProtocol[renzoArbState]
	ETH          token.Token
	WETH         token.Token
	WstETH       token.Token
	ezETH        token.Token
	oracleWeth   common.Address
	oracleWstETH common.Address
}

type renzoArbProtocolFactory struct {
	protocol.BaseFactory
	ETH          token.Token
	WETH         token.Token
	WstETH       token.Token
	ezETH        token.Token
	oracleWeth   common.Address
	oracleWstETH common.Address

	protocol *renzoArbProtocol
}

type renzoArbState struct {
	TokenTimeDiscountBPSwETH   *big.Int `json:"tb"`
	TokenTimeDiscountBPSwstETH  *big.Int `json:"tbs"`
	SweepBatchSize              *big.Int `json:"sb"`
	BridgeFeeShare              *big.Int `json:"bf"`
	LastPrice                   *big.Int `json:"lp"`
	PriceWETH                   *big.Int `json:"pw"`
	PriceWstETH                 *big.Int `json:"ps"`
}

func (f *renzoArbProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {

	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.Supports(to) && p.Supports(from) && to.Equals(f.ezETH) && !from.Equals(f.ezETH) {
		return []protocol.Protocol{p}
	}
	return nil
}


func (p *renzoArbProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), &renzoArbABI)
	oracleWeth := multicall.NewContract(p.oracleWeth, &oracleABI)
	oracleWstETH := multicall.NewContract(p.oracleWstETH, &oracleABI)
	return []*multicall.ContractCall{
		mc.Call("tokenTimeDiscountBasisPoints", p.WETH.Address()),
		mc.Call("tokenTimeDiscountBasisPoints", p.WstETH.Address()),
		mc.Call("sweepBatchSize"),            
		mc.Call("bridgeFeeShare"),            
		mc.Call("getMintRate"),               
		oracleWeth.Call("latestRoundData"),   
		oracleWstETH.Call("latestRoundData"), 
	}
}

func (p *renzoArbProtocol) NormalizeState(raw any, blockNumber uint64) any {

	raws := raw.([]any)
	st := &renzoArbState{
		TokenTimeDiscountBPSwETH:   raws[0].(*big.Int),
		TokenTimeDiscountBPSwstETH: raws[1].(*big.Int),
		SweepBatchSize:             raws[2].(*big.Int),
		BridgeFeeShare:             raws[3].(*big.Int),

		// getMintRate() returns (lastPrice, lastPriceTimestamp)
		LastPrice: raws[4].([]any)[0].(*big.Int),

		// price returns struct: (roundId, answer, startedAt, updatedAt, answeredInRound)
		PriceWETH:   toBig(raws[5].([]any)[1].(*big.Int)),
		PriceWstETH: toBig(raws[6].([]any)[1].(*big.Int)),
	}
	return st
}

func toBig(v any) *big.Int {
	switch val := v.(type) {
	case *big.Int:
		return val
	case int:
		return big.NewInt(int64(val))
	case int64:
		return big.NewInt(val)
	case uint64:
		return new(big.Int).SetUint64(val)
	case float64:
		return big.NewInt(int64(val))
	default:
		return big.NewInt(0)
	}
}

func NewrenzoArbProtocolFactory(ctx protocol.Context, name name.ProtocolName, _ETH token.Token, _WETH token.Token, _wstETH token.Token, _ezETH token.Token, oracleWeth common.Address, oracleWstETH common.Address, proxy common.Address) protocol.Factory {
	f := &renzoArbProtocolFactory{ETH: _ETH, WETH: _WETH, WstETH: _wstETH, ezETH: _ezETH, oracleWeth: oracleWeth, oracleWstETH: oracleWstETH}
	f.EnsureBaseFactory(ctx, proxy, name)
	p := &renzoArbProtocol{ETH: _ETH, WETH: _WETH, WstETH: _wstETH, ezETH: _ezETH, oracleWeth: oracleWeth, oracleWstETH: oracleWstETH}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{proxy}, nil)

	p.EnsureBaseProtocol(f, proxy)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true
	f.protocol = p
	return f
}

func (p *renzoArbProtocol) Supports(t token.Token) bool {
	return p.ETH.Equals(t) || p.WstETH.Equals(t) || p.WETH.Equals(t) || p.ezETH.Equals(t)
}

func (p *renzoArbProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.ezETH.Equals(to) && p.WETH.Equals(from) {

			out256, _ := Deposit(uint256.MustFromBig(input), uint256.MustFromBig(state.SweepBatchSize), uint256.MustFromBig(state.BridgeFeeShare), uint256.MustFromBig(state.PriceWETH), uint256.MustFromBig(state.TokenTimeDiscountBPSwETH), uint256.MustFromBig(state.LastPrice))
			output = out256.ToBig()
		} else if p.ezETH.Equals(to) && p.WstETH.Equals(from) {

			out256, _ := Deposit(uint256.MustFromBig(input), uint256.MustFromBig(state.SweepBatchSize), uint256.MustFromBig(state.BridgeFeeShare), uint256.MustFromBig(state.PriceWstETH), uint256.MustFromBig(state.TokenTimeDiscountBPSwstETH), uint256.MustFromBig(state.LastPrice))
			output = out256.ToBig()
		} else if p.ezETH.Equals(to) && p.ETH.Equals(from) {

			out256, _ := DepositETH(uint256.MustFromBig(input), uint256.MustFromBig(state.SweepBatchSize), uint256.MustFromBig(state.BridgeFeeShare), uint256.MustFromBig(state.TokenTimeDiscountBPSwETH), uint256.MustFromBig(state.LastPrice))
			output = out256.ToBig()
		}
		return output, gas, nil
	}
}


func _deposit(
	tokenEthValue *uint256.Int,  
	tokenTimeDiscountBPS *uint256.Int, // tokenTimeDiscountBasisPoints[_token]
	lastPrice *uint256.Int,
) (*uint256.Int, error) {

	// timeBasedDiscount = (tokenTimeDiscountBasisPoints[_token] * _tokenEthValue) / 10000
	timeBasedDiscount := new(uint256.Int).Mul(tokenTimeDiscountBPS, tokenEthValue)
	divisor := uint256.NewInt(10000)
	timeBasedDiscount.Div(timeBasedDiscount, divisor)
	// _tokenEthValue -= timeBasedDiscount
	tokenEthValue.Sub(tokenEthValue, timeBasedDiscount)

	// xezETHAmount = (1e18 * _tokenEthValue) / lastPrice
	numerator := new(uint256.Int).Mul(uint256.NewInt(1e18), tokenEthValue)
	xezETHAmount := numerator.Div(numerator, lastPrice)

	return xezETHAmount, nil
}


func DepositETH(
	input *uint256.Int, 
	sweepBatchSize *uint256.Int,
	bridgeFeeShare *uint256.Int,
	tokenTimeDiscountBasisPoints *uint256.Int,
	lastPrice *uint256.Int,
) (*uint256.Int, error) {

	// bridgeFee = min(sweepBatchSize, input) * bridgeFeeShare / 10000
	var minValue *uint256.Int
	if input.Cmp(sweepBatchSize) < 0 {
		minValue = new(uint256.Int).Set(input)
	} else {
		minValue = new(uint256.Int).Set(sweepBatchSize)
	}

	bridgeFee := new(uint256.Int).Mul(minValue, bridgeFeeShare)
	divisor := uint256.NewInt(10000)
	bridgeFee.Div(bridgeFee, divisor)

	// remainingAmount = input - bridgeFee
	remainingAmount := new(uint256.Int).Sub(input, bridgeFee)

	return _deposit(remainingAmount, tokenTimeDiscountBasisPoints, lastPrice)
}


func Deposit(
	amountIn *uint256.Int, // _amountIn
	sweepBatchSize *uint256.Int, 
	bridgeFeeShare *uint256.Int, 
	price *uint256.Int,
	tokenTimeDiscountBasisPoints *uint256.Int,
	lastPrice *uint256.Int,
) (*uint256.Int, error) {
	// ============= bridgeFee = min(sweepBatchSize, amountIn) * bridgeFeeShare / 10000 ==========
	minValue := new(uint256.Int)

	if amountIn.Cmp(sweepBatchSize) < 0 {
		minValue.Set(amountIn)
	} else {
		minValue.Set(sweepBatchSize)

	}
	bridgeFee := new(uint256.Int).Mul(minValue, bridgeFeeShare)
	bridgeFee.Div(bridgeFee, uint256.NewInt(10000))

	// ============= _amountIn -= bridgeFee ==========
	remainingAmount := new(uint256.Int).Sub(amountIn, bridgeFee)

	// ============= tokenEthValue = remainingAmount * price / 1e18 ==========
	tokenEthValue := new(uint256.Int).Mul(remainingAmount, price)
	tokenEthValue.Div(tokenEthValue, uint256.NewInt(1e18))

	return _deposit(tokenEthValue, tokenTimeDiscountBasisPoints, lastPrice)
}

func (p *renzoArbProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	// num1 := big.NewInt(1)
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var call openocean.IOpenOceanCallerCallDescription
	var data []byte
	if (p.WETH.Equals(from) || p.WstETH.Equals(from)) && p.ezETH.Equals(to) {
		data, _ = renzoArbABI.Pack("deposit", from.Address(), amount, big.NewInt(0), big.NewInt(8888888888))
		call = b.BuildCallWithTarget(data, p.Address())

	} else if p.ETH.Equals(from) {
		data, _ = renzoArbABI.Pack("depositETH", big.NewInt(0), big.NewInt(8888888888))
		call = b.BuildCallWithTargetAndValue(data, p.Address(), amount)
	}

	bias := big.NewInt(4)
	if from.Native() {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {

		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
