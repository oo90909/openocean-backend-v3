package staking

import (
	"errors"
	"fmt"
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
)

var computetvlABI, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [
      {
        "internalType": "uint256",
        "name": "_referralId",
        "type": "uint256"
      }
    ],
    "name": "depositETH",
    "outputs": [],
    "stateMutability": "payable",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "calculateTVLs",
    "outputs": [
      {
        "internalType": "uint256[][]",
        "name": "",
        "type": "uint256[][]"
      },
      {
        "internalType": "uint256[]",
        "name": "",
        "type": "uint256[]"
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
    "inputs": [],
    "name": "getCollateralTokensLength",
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
]
`))

// 0xbf5495Efe5DB9ce00f80364C8B423567e58d2110
var ezTokenABI, _ = abi.JSON(strings.NewReader(`[{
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
}]
`))

// 0x682C9Ee10E1F4bB820758F662BE0851D05150024
var withdrawQueenABI, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [{ "internalType": "address", "name": "", "type": "address" }],
    "name": "withdrawalBufferTarget",
    "outputs": [{ "internalType": "uint256", "name": "", "type": "uint256" }],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [{ "internalType": "address", "name": "", "type": "address" }],
    "name": "claimReserve",
    "outputs": [{ "internalType": "uint256", "name": "", "type": "uint256" }],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [{ "internalType": "address", "name": "_asset", "type": "address" }],
    "name": "getQueueDeficit",
    "outputs": [{ "internalType": "uint256", "name": "", "type": "uint256" }],
    "stateMutability": "view",
    "type": "function"
  }
]
`))

// 0x5efc9d10e42fb517456f4ac41eb5e2ebe42c8918
var InstantWithdrawer, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [{ "internalType": "address", "name": "_redeemToken", "type": "address" }],
    "name": "getBufferDetails",
    "outputs": [
      { "internalType": "uint256", "name": "bufferCapacity", "type": "uint256" },
      { "internalType": "uint256", "name": "bufferAvailable", "type": "uint256" },
      { "internalType": "uint256", "name": "drawDownLimit", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "maxFeeBps",
    "outputs": [{ "internalType": "uint256", "name": "", "type": "uint256" }],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "minFeeBps",
    "outputs": [{ "internalType": "uint256", "name": "", "type": "uint256" }],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [
      { "internalType": "uint256", "name": "_ezEthAmount", "type": "uint256" },
      { "internalType": "address", "name": "_redeemToken", "type": "address" },
      { "internalType": "uint256", "name": "_minOut", "type": "uint256" }
    ],
    "name": "withdraw",
    "outputs": [],
    "stateMutability": "nonpayable",
    "type": "function"
  }
]
`))

//0x74a09653a083691711cf8215a6ab074bb4e99ef5

var depositABI, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [
      { "internalType": "contract IERC20", "name": "_collateralToken", "type": "address" },
      { "internalType": "uint256", "name": "_amount", "type": "uint256" },
      { "internalType": "uint256", "name": "_referralId", "type": "uint256" }
    ],
    "name": "deposit",
    "outputs": [],
    "stateMutability": "nonpayable",
    "type": "function"
  },
  {
    "inputs": [
      { "internalType": "uint256", "name": "_referralId", "type": "uint256" }
    ],
    "name": "depositETH",
    "outputs": [],
    "stateMutability": "payable",
    "type": "function"
  }
]
`))

type renzoProtocol struct {
	protocol.BaseStatefulProtocol[renzoState]
	ETH     token.Token
	ezToken token.Token
	stToken token.Token
}

type renzoProtocol2 struct {
	protocol.BaseStatefulProtocol[renzoState2]
	ETH           token.Token
	ezToken       token.Token
	stToken       token.Token
	withdrawQueen common.Address
	proxy         common.Address
}

type renzoProtocolFactory struct {
	protocol.BaseFactory
	ETH     token.Token
	ezToken token.Token
	stToken token.Token

	protocol *renzoProtocol
}
type renzoProtocol2Factory struct {
	protocol.BaseFactory
	ETH           token.Token
	ezToken       token.Token
	stToken       token.Token
	withdrawQueen common.Address
	proxy         common.Address
	protocol      *renzoProtocol2
}

type renzoState struct {
	tvl         *big.Int `json:"tvl"`
	totalSupply *big.Int `json:"tS"`
}

type renzoState2 struct {
	tvl         *big.Int `json:"tvl"`
	totalSupply *big.Int `json:"tS"`
	//withdraw合约需要的
	bufferCapacityST  *big.Int `json:"bcS"`
	bufferAvailableST *big.Int `json:"baS"`
	drawDownLimitST   *big.Int `json:"ddS"`

	bufferCapacityETH  *big.Int `json:"bc"`
	bufferAvailableETH *big.Int `json:"ba"`
	drawDownLimitETH   *big.Int `json:"dd"`

	minFeeBps *big.Int `json:"mF"`
	maxFeeBps *big.Int `json:"xF"`
}

func (f *renzoProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	fmt.Println(" GetProtocols called ")
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if (p.stToken.Equals(from) || p.ETH.Equals(from)) && p.ezToken.Equals(to) {
		return []protocol.Protocol{p}

	}
	return nil
}

func (f *renzoProtocol2Factory) GetProtocols(from, to token.Token) []protocol.Protocol {
	fmt.Println(" GetProtocols called ")
	if from.Equals(to) {
		return nil
	}
	m := f.protocol
	if condition := m.ezToken.Equals(from) && (m.stToken.Equals(to) || m.ETH.Equals(to)); condition {
		return []protocol.Protocol{m}

	}
	return nil
}

func (p *renzoProtocol) Calls() []*multicall.ContractCall {
	fmt.Println(" RenzoProtocol1 Calls called ")
	// 返回一个空的 ContractCall 指针切片
	mc := multicall.NewContract(p.Address(), &computetvlABI)
	token := multicall.NewContract(p.ezToken.Address(), &ezTokenABI)

	return []*multicall.ContractCall{
		mc.Call("calculateTVLs"), //成功
		token.Call("totalSupply"),
	}
}

func (p *renzoProtocol2) Calls() []*multicall.ContractCall {
	fmt.Println(" RenzoProtocol2 Calls called ")
	// 返回一个空的 ContractCall 指针切片
	mc := multicall.NewContract(p.proxy, &computetvlABI)
	InstantWithdrawer := multicall.NewContract(p.Address(), &InstantWithdrawer)
	token := multicall.NewContract(p.ezToken.Address(), &ezTokenABI)

	return []*multicall.ContractCall{
		mc.Call("calculateTVLs"), //成功
		token.Call("totalSupply"),

		InstantWithdrawer.Call("getBufferDetails", p.stToken.Address()), //成功
		InstantWithdrawer.Call("getBufferDetails", p.ETH.Address()),     //成功
		InstantWithdrawer.Call("maxFeeBps"),                             //成功
		InstantWithdrawer.Call("minFeeBps"),                             //成功
	}
}

func (p *renzoProtocol) NormalizeState(raw any, blockNumber uint64) any {
	fmt.Println(" RenzoProtocol1 NormalizeState called ")
	raws := raw.([]any)
	return &renzoState{
		tvl:         raws[0].([]any)[2].(*big.Int),
		totalSupply: raws[1].(*big.Int),
	}
}

func (p *renzoProtocol2) NormalizeState(raw any, blockNumber uint64) any {
	fmt.Println(" RenzoProtocol2 NormalizeState called ")
	raws := raw.([]any)
	return &renzoState2{
		tvl:         raws[0].([]any)[2].(*big.Int),
		totalSupply: raws[1].(*big.Int),

		bufferCapacityST:   raws[2].([]any)[0].(*big.Int),
		bufferAvailableST:  raws[2].([]any)[1].(*big.Int),
		drawDownLimitST:    raws[2].([]any)[2].(*big.Int),
		bufferCapacityETH:  raws[3].([]any)[0].(*big.Int),
		bufferAvailableETH: raws[3].([]any)[1].(*big.Int),
		drawDownLimitETH:   raws[3].([]any)[2].(*big.Int),
		minFeeBps:          raws[4].(*big.Int),
		maxFeeBps:          raws[5].(*big.Int),
	}
}

func NewRenzoProtocolFactory(ctx protocol.Context, name name.ProtocolName, _ETH token.Token, _ezToken token.Token, stToken token.Token, proxy common.Address) protocol.Factory {
	fmt.Println(" NewRenzoProtocolFactory called ")
	f := &renzoProtocolFactory{ETH: _ETH, ezToken: _ezToken, stToken: stToken}
	f.EnsureBaseFactory(ctx, proxy, name) //必须加，第二个参数是factory地址

	p := &renzoProtocol{ETH: _ETH, ezToken: _ezToken, stToken: stToken}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{proxy}, nil)

	p.EnsureBaseProtocol(f, proxy)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true
	f.protocol = p

	return f
}

func NewRenzo2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, _ETH token.Token, _ezToken token.Token, stToken token.Token, proxy common.Address, withdrawQueen common.Address, InstantWithdrawer common.Address) protocol.Factory {
	fmt.Println(" NewRenzoProtocolFactory called ")
	f := &renzoProtocol2Factory{ETH: _ETH, ezToken: _ezToken, stToken: stToken, withdrawQueen: withdrawQueen, proxy: proxy}
	f.EnsureBaseFactory(ctx, InstantWithdrawer, name) //必须加，第二个参数是factory地址

	m := &renzoProtocol2{ETH: _ETH, ezToken: _ezToken, stToken: stToken, withdrawQueen: withdrawQueen, proxy: proxy}
	m.EnsureStatefulLogSubscriber(f.Context(), []common.Address{InstantWithdrawer}, nil)

	m.EnsureBaseProtocol(f, InstantWithdrawer)
	m.LogSubscriberConfig.PollingBlocks = m.ChainId().BlocksInDuration(time.Minute)
	m.Flgs.Sendable = true
	f.protocol = m

	return f
}

func (p *renzoProtocol) Supports(t token.Token) bool {
	return p.ezToken.Equals(t) || p.stToken.Equals(t) || p.ETH.Equals(t)
}

func (p *renzoProtocol2) Supports(t token.Token) bool {
	return p.ezToken.Equals(t) || p.stToken.Equals(t) || p.ETH.Equals(t)
}

// compute的标准格式
func (p *renzoProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	fmt.Println(" RenzoProtocol1 Compute called ")
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.ezToken.Equals(to) && (p.ETH.Equals(from) || p.stToken.Equals(from)) {
			output, _ = calculateMintAmount(state.tvl, input, state.totalSupply)
		} else {
			output = big.NewInt(0)
		}
		return output, gas, nil
	}
}

func (p *renzoProtocol2) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	fmt.Println(" RenzoProtocol2 Compute called ")
	state := p.State(blockNumber)
	if state == nil {
		fmt.Println(" RenzoProtocol2 Compute state is nil ")
		return nil
	}
	fmt.Print("from is: ", from.Address(), ", to is: ", to.Address(), "\n")
	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.stToken.Equals(to) && p.ezToken.Equals(from) {
			fmt.Println(" RenzoProtocol2 Compute withdraw stToken called ")
			bufferAftterWithdraw := getBufferAfterWithdraw(state.bufferAvailableST, input, state.tvl, state.totalSupply)
			output = getWithdrawOutput(state.bufferCapacityST, state.drawDownLimitST, bufferAftterWithdraw, state.minFeeBps, state.maxFeeBps, input, state.tvl, state.totalSupply)
		} else if p.ETH.Equals(to) && p.ezToken.Equals(from) {
			fmt.Println(" RenzoProtocol2 Compute withdraw eth called ")
			bufferAftterWithdraw := getBufferAfterWithdraw(state.bufferAvailableETH, input, state.tvl, state.totalSupply)
			output = getWithdrawOutput(state.bufferCapacityETH, state.drawDownLimitETH, bufferAftterWithdraw, state.minFeeBps, state.maxFeeBps, input, state.tvl, state.totalSupply)
		} else {
			output = big.NewInt(0)
		}
		fmt.Println(" RenzoProtocol2 Compute output: ", output.String())
		return output, gas, nil
	}
}

func getWithdrawOutput(
	bufferCapacity *big.Int,
	drawDownLimit *big.Int,
	bufferAfterWithdraw *big.Int,
	minFeeBps *big.Int,
	maxFeeBps *big.Int,
	input *big.Int,
	tvl *big.Int,
	totalSupply *big.Int,
) *big.Int {
	if bufferAfterWithdraw.Cmp(drawDownLimit) <= 0 {
		// 如果 bufferAfterWithdraw <= drawDownLimit，返回 0
		return big.NewInt(0)
	}
	constant := big.NewInt(10_000) // ONE_HUNDRED_IN_BIPS = 10000

	// remainingCapacityBps = 10000 * (bufferAfterWithdraw - drawDownLimit) / (bufferCapacity - drawDownLimit)
	num := new(big.Int).Sub(bufferAfterWithdraw, drawDownLimit)
	num.Mul(num, constant)

	den := new(big.Int).Sub(bufferCapacity, drawDownLimit)

	remainingCapacityBps := new(big.Int).Div(num, den)

	// if remainingCapacityBps > 10000 -> return minFeeBps
	if remainingCapacityBps.Cmp(constant) > 0 {
		return new(big.Int).Set(minFeeBps)
	}

	// fee = minFeeBps + ((maxFeeBps - minFeeBps) * (10000 - remainingCapacityBps)) / 10000
	diff := new(big.Int).Sub(maxFeeBps, minFeeBps)
	oneMinus := new(big.Int).Sub(constant, remainingCapacityBps)

	tmp := new(big.Int).Mul(diff, oneMinus)
	tmp.Div(tmp, constant)

	feeBps := new(big.Int).Add(minFeeBps, tmp)

	receive := new(big.Int).Div(new(big.Int).Mul(input, tvl), totalSupply)
	feeAmount := new(big.Int).Div(new(big.Int).Mul(receive, feeBps), constant)
	output := new(big.Int).Sub(receive, feeAmount)
	return output
}

func getBufferAfterWithdraw(bufferAvailable *big.Int, input *big.Int, tvl *big.Int, totalSupply *big.Int) *big.Int {
	// 临时变量避免修改原始输入
	temp := new(big.Int).Mul(input, tvl)              // input * tvl
	temp.Div(temp, totalSupply)                       // (input * tvl) / totalSupply
	output := new(big.Int).Sub(bufferAvailable, temp) // bufferAvailable - 上面结果
	return output
}

func calculateMintAmount(_currentValueInProtocol, _newValueAdded, _existingEzSupply *big.Int) (*big.Int, error) {
	// 如果当前协议价值或现有供应量为 0，直接返回新增价值
	if _currentValueInProtocol.Sign() == 0 || _existingEzSupply.Sign() == 0 {
		return new(big.Int).Set(_newValueAdded), nil
	}

	// mintAmount = (existingEz Supply * newValueAdded) / currentValueInProtocol
	numerator := new(big.Int).Mul(_existingEzSupply, _newValueAdded)
	mintAmount := new(big.Int).Div(numerator, _currentValueInProtocol)

	// Sanity check
	if mintAmount.Sign() == 0 {
		return nil, errors.New("InvalidTokenAmount: calculated mint amount is zero")
	}

	return mintAmount, nil
}

// 这的*trade.CallsBuilder是怎么初始化的？
func (p *renzoProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	fmt.Println(" RenzoProtocol BuildCalls called ")
	amount := constants.BigOne
	// num1 := big.NewInt(1)
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	// IERC20 _collateralToken,
	// uint256 _amount,
	// uint256 _referralId

	var call openocean.IOpenOceanCallerCallDescription
	var data []byte
	if p.stToken.Equals(from) {
		data, _ = depositABI.Pack("deposit", from.Address(), amount, big.NewInt(0))
		call = b.BuildCallWithTarget(data, p.Address())

	} else if p.ETH.Equals(from) {
		data, _ = depositABI.Pack("depositETH", big.NewInt(0))

	}

	bias := big.NewInt(4)
	if from.Native() {
		call = b.BuildCallWithTargetAndValue(data, p.Address(), amount)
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

// 这的*trade.CallsBuilder是怎么初始化的？
func (p *renzoProtocol2) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	fmt.Println(" RenzoProtocol2 BuildCalls called ")
	amount := constants.BigOne
	// num1 := big.NewInt(1)
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	// IERC20 _collateralToken,
	// uint256 _amount,
	// uint256 _referralId

	var call openocean.IOpenOceanCallerCallDescription
	var data []byte

	data, _ = InstantWithdrawer.Pack("withdraw", amount, to.Address(), big.NewInt(0))
	call = b.BuildCallWithTarget(data, p.Address())

	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}

}
