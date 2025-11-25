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

var renzoLineaABI, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [],
    "name": "sweepBatchSize",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [
      { "internalType": "address", "name": "", "type": "address" }
    ],
    "name": "tokenTimeDiscountBasisPoints",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "bridgeFeeShare",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "getMintRate",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" },
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [
      { "internalType": "contract IERC20", "name": "_token", "type": "address" },
      { "internalType": "uint256", "name": "_amountIn", "type": "uint256" },
      { "internalType": "uint256", "name": "_minOut", "type": "uint256" },
      { "internalType": "uint256", "name": "_deadline", "type": "uint256" }
    ],
    "name": "deposit",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "nonpayable",
    "type": "function"
  },
  {
    "inputs": [
      { "internalType": "uint256", "name": "_minOut", "type": "uint256" },
      { "internalType": "uint256", "name": "_deadline", "type": "uint256" }
    ],
    "name": "depositETH",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "payable",
    "type": "function"
  }
]`))

type renzoLineaProtocol struct {
	protocol.BaseStatefulProtocol[renzoLineaState]
	ETH   token.Token
	ezETH token.Token
}

type renzoLineaProtocolFactory struct {
	protocol.BaseFactory
	ETH      token.Token
	ezETH    token.Token
	protocol *renzoLineaProtocol
}

type renzoLineaState struct {
	tokenTimeDiscountBPSwETH *big.Int `json:"tb"`
	sweepBatchSize           *big.Int `json:"sb"`
	bridgeFeeShare           *big.Int `json:"bf"`
	lastPrice                *big.Int `json:"lp"`
}

func (f *renzoLineaProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {

	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if from.Equals(f.ETH) && to.Equals(f.ezETH) {
		return []protocol.Protocol{p}
	}
	return nil
}

//tokenTimeDiscountBPS=tokenTimeDiscountBasisPoints[_token] 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33
//      uint256 public sweepBatchSize; 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33
//    	uint256 public bridgeFeeShare; 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33
//lastPrice, _ := getMintRate() : 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33
//price:
//oracle:=tokenOracleLookup[0x82af49447d8a07e3bd95bd0d56f35241523fbab1(weth)、0x5979d7b546e38e414f7e9822514be443a4800529(wstETH)] 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33
//(, int256 price, , uint256 timestamp, ) = oracle.latestRoundData();

func (p *renzoLineaProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), &renzoLineaABI)

	// 返回一个空的 ContractCall 指针切片
	return []*multicall.ContractCall{
		mc.Call("tokenTimeDiscountBasisPoints", p.ETH.Address()),
		mc.Call("sweepBatchSize"), //成功
		mc.Call("bridgeFeeShare"), //成功
		mc.Call("getMintRate"),    //成功

	}
}

func (p *renzoLineaProtocol) NormalizeState(raw any, blockNumber uint64) any {

	raws := raw.([]any)
	st := &renzoLineaState{
		tokenTimeDiscountBPSwETH: raws[0].(*big.Int),
		sweepBatchSize:           raws[1].(*big.Int),
		bridgeFeeShare:           raws[2].(*big.Int),
		// getMintRate() returns (lastPrice, lastPriceTimestamp)
		lastPrice: raws[3].([]any)[0].(*big.Int),
	}
	return st
}

func NewrenzoLineaProtocolFactory(ctx protocol.Context, name name.ProtocolName, _ETH token.Token, _ezETH token.Token, proxy common.Address) protocol.Factory {
	f := &renzoLineaProtocolFactory{ETH: _ETH, ezETH: _ezETH}
	f.EnsureBaseFactory(ctx, proxy, name) //必须加，第二个参数是factory地址
	p := &renzoLineaProtocol{ETH: _ETH, ezETH: _ezETH}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{proxy}, nil)

	p.EnsureBaseProtocol(f, proxy)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true
	f.protocol = p
	return f
}

func (p *renzoLineaProtocol) Supports(t token.Token) bool {
	return p.ETH.Equals(t) || p.ezETH.Equals(t)
}

// compute的标准格式
func (p *renzoLineaProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int

		out256, _ := DepositETH(uint256.MustFromBig(input), uint256.MustFromBig(state.sweepBatchSize), uint256.MustFromBig(state.bridgeFeeShare), uint256.MustFromBig(state.tokenTimeDiscountBPSwETH), uint256.MustFromBig(state.lastPrice))
		output = out256.ToBig()

		return output, gas, nil
	}
}

//tokenTimeDiscountBPS=tokenTimeDiscountBasisPoints[_token] 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33
//lastPrice, _ := getMintRate() : 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33
//tokenOracleLookup[0x82af49447d8a07e3bd95bd0d56f35241523fbab1] 0x2EfA125B4fcD5B082a4233BA55b53FeB2Fb4Ff33

// 这的*trade.CallsBuilder是怎么初始化的？
func (p *renzoLineaProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	// num1 := big.NewInt(1)
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var call openocean.IOpenOceanCallerCallDescription
	var data []byte

	data, _ = renzoLineaABI.Pack("depositETH", big.NewInt(0), big.NewInt(8888888888))
	call = b.BuildCallWithTargetAndValue(data, p.Address(), amount)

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
