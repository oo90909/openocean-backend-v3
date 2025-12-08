package Hypeduel

import (
	"errors"
	"fmt"
	"math"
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

var HypABI, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [],
    "name": "totalRaisedBonding",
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
    "name": "circulatingSupply",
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
    "name": "finalTokenSupply",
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
    "name": "scaledCurveExponent",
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
    "name": "getTargetAmount",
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
  "name": "totalRaisedBonding",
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
      "internalType": "uint256",
      "name": "_tokenAmount",
      "type": "uint256"
    },
    {
      "internalType": "uint256",
      "name": "_minTradingTokenOut",
      "type": "uint256"
    }
  ],
  "name": "sell",
  "outputs": [],
  "stateMutability": "nonpayable",
  "type": "function"
},
{
  "inputs": [
    {
      "internalType": "uint256",
      "name": "_amount",
      "type": "uint256"
    },
    {
      "internalType": "uint256",
      "name": "_minTokensOut",
      "type": "uint256"
    }
  ],
  "name": "buy",
  "outputs": [],
  "stateMutability": "nonpayable",
  "type": "function"
}
]
`))

var (
	TokenA = "0x058dACd434464Db23e8299465D4eA0D0589350e7"
	TokenB = "0x3A3EB2EA4B1163b95047455D51bDd08f8942f6F2"
	TokenC = "0x421514e081a069f93d5cb3f9411e7e58ca59a6da"
	TokenD = "0x0eE5BEA3D76E3A23cc7e156b8306D2225383947a"
)

func (p *HypeduelProtocol) Supports(t token.Token) bool {
	fmt.Println(" Checking if HypeduelProtocol Supports function ")
	addr := t.Address().String()

	return addr == p.B3.Address().String() ||
		addr == TokenA ||
		addr == TokenB ||
		addr == TokenC ||
		addr == TokenD
}

type HypeduelProtocol struct {
	protocol.BaseStatefulProtocol[HypeduelState]
	asset token.Token
	B3    token.Token
}

type HypeduelProtocolFactory struct {
	protocol.BaseFactory
	B3        token.Token
	protocols map[common.Address]protocol.Protocol
}

type HypeduelState struct {
	currentRaisedInCurve *big.Int `json:"cri"`
	circulatingSupply    *big.Int `json:"cs"`
	//withdraw合约需要的
	targetAmount        *big.Int `json:"ta"`
	finalTokenSupply    *big.Int `json:"fts"`
	scaledCurveExponent *big.Int `json:"sce"`

	totalRaisedBonding *big.Int `json:"trb"`
	//withdraw合约需要的

}

func (f *HypeduelProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {

	var asset token.Token
	if from.Equals(f.B3) {
		asset = to
	} else {
		asset = from
	}
	if p, ok := f.protocols[asset.Address()]; ok {
		fmt.Println(" Found HypeduelProtocol in GetProtocols ")
		return []protocol.Protocol{p}
	}
	return nil
}

// currentRaisedInCurve *uint256.Int,		//    uint256 public totalRaisedBonding; // Total trading tokens raised during bonding
// circulatingSupply *uint256.Int,	    //uint256 public circulatingSupply;
// targetAmount *uint256.Int,			//    function getTargetAmount() external view initializedGuard returns (uint256) {
//     								//	return targetAmount;
// 									//	}
// finalTokenSupply *uint256.Int,		        //uint256 public finalTokenSupply; // Total tokens at the end of bonding phase
// scaledCurveExponent *uint256.Int, //   UD60x18 public scaledCurveExponent; // 1 / (1 + aggressivenessFactor)
//uint256 public totalRaisedBonding; // Total trading tokens raised during bonding

func (p *HypeduelProtocol) Calls() []*multicall.ContractCall {
	fmt.Println(" Creating HypeduelProtocol Calls function ")
	// 返回一个空的 ContractCall 指针切片
	mc := multicall.NewContract(p.Address(), &HypABI)

	return []*multicall.ContractCall{
		mc.Call("totalRaisedBonding"),
		mc.Call("circulatingSupply"),
		mc.Call("getTargetAmount"),
		mc.Call("finalTokenSupply"),
		mc.Call("scaledCurveExponent"),
		mc.Call("totalRaisedBonding"),
	}
}

func (p *HypeduelProtocol) NormalizeState(raw any, blockNumber uint64) any {
	fmt.Println(" Normalizing Hypeduel State ")
	raws := raw.([]any)
	return &HypeduelState{
		currentRaisedInCurve: raws[0].(*big.Int),
		circulatingSupply:    raws[1].(*big.Int),
		targetAmount:         raws[2].(*big.Int),
		finalTokenSupply:     raws[3].(*big.Int),
		scaledCurveExponent:  raws[4].(*big.Int),
		totalRaisedBonding:   raws[5].(*big.Int),
	}
}

func NewHypeduelProtocolFactory(ctx protocol.Context, name name.ProtocolName, Hypeduel common.Address, asset token.Token, B3 token.Token) *HypeduelProtocolFactory {
	fmt.Println(" Creating HypeduelProtocolFactory ")

	f := &HypeduelProtocolFactory{B3: B3, protocols: make(map[common.Address]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, Hypeduel, name) //必须加，第二个参数是factory地址

	return f
}

// Add 方法向 HypeduelProtocolFactory 添加一个新的协议模块
// 参数:
//   - module: common.Address 类型，表示要添加的模块地址
//
// 返回值:
//   - *HypeduelProtocolFactory: 返回工厂实例本身，支持链式调用
func (f *HypeduelProtocolFactory) Add(module token.Token) *HypeduelProtocolFactory {
	fmt.Println(" Adding module to HypeduelProtocolFactory ")
	p := &HypeduelProtocol{asset: module, B3: f.B3}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{module.Address()}, p.ProcessLog)
	// 确保协议能够订阅和处理状态日志
	// 参数包括上下文、模块地址列表和日志处理函数
	p.LogSubscriberConfig.Transfers = []token.Token{module, f.B3}
	// 配置代币转账监听器，设置要监控的代币类型
	p.EnsureBaseProtocol(f, module.Address())
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true

	// 设置协议标志
	f.protocols[module.Address()] = p
	return f
	// 将新创建的协议实例存储到工厂的协议映射中
	// 使用模块地址作为键
}

// 返回工厂实例以支持链式调用

// compute的标准格式
func (p *HypeduelProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	fmt.Println(" Creating HypeduelProtocol Compute function ")

	state := p.State(blockNumber)
	if state == nil {
		fmt.Println(" HypeduelProtocol Compute state is nil ")
		return nil
	}
	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		fmt.Println("from is:", from.Address().Hex())
		fmt.Println("to is:", to.Address().Hex())
		fmt.Println("p.B3 is:", p.B3.Address().Hex())
		fmt.Println("p.asset is:", p.asset.Address().Hex())
		if p.B3.Equals(from) && (p.asset.Equals(to)) {
			fmt.Println(" B3 is from ")
			_, _, out256, _ := ComputeBondingResult(
				uint256.MustFromBig(input),
				uint256.MustFromBig(state.currentRaisedInCurve),
				uint256.MustFromBig(state.circulatingSupply),
				uint256.MustFromBig(state.targetAmount),
				uint256.MustFromBig(state.finalTokenSupply),
				uint256.MustFromBig(state.scaledCurveExponent), // UD60x18 scaled (1e18)
			)
			output = out256.ToBig()

		} else if p.asset.Equals(from) && p.B3.Equals(to) {
			fmt.Println(" Asset is from ")
			_, out256, _, _ := SellBondingCurve(uint256.MustFromBig(input),
				uint256.NewInt(0),
				uint256.MustFromBig(state.circulatingSupply),
				uint256.MustFromBig(state.totalRaisedBonding),
				uint256.MustFromBig(state.finalTokenSupply),
				uint256.MustFromBig(state.targetAmount),
				uint256.MustFromBig(state.scaledCurveExponent), // UD60x18 scaled (1e18)
			)
			output = out256.ToBig()
		}
		fmt.Println("not at all")
		return output, gas, nil
	}
}

func (p *HypeduelProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	fmt.Println(" Creating HypeduelProtocol BuildCalls function ")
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
	if p.B3.Equals(from) && p.asset.Equals(to) {
		data, _ = HypABI.Pack("buy", amount, big.NewInt(0))
		call = b.BuildCallWithTarget(data, p.Address())
	} else if p.asset.Equals(from) && p.B3.Equals(to) {
		data, _ = HypABI.Pack("sell", amount, big.NewInt(0))
		call = b.BuildCallWithTarget(data, p.Address())
	}
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

// BPS denominator
const BPS_DENOMINATOR = 10000

const FEE_BPS = 300

// scale for UD60x18 (exponent scaling)
var UD60x18Scale = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil) // 1e18

// helpers: convert uint256.Int <-> big.Float

// u256ToBigInt returns a copy of the underlying big.Int
func u256ToBigInt(u *uint256.Int) *big.Int {
	if u == nil {
		return big.NewInt(0)
	}
	b := new(big.Int)
	b.Set(u.ToBig())
	return b
}

// u256ToBigFloat returns big.Float representing the integer value
func u256ToBigFloat(u *uint256.Int) *big.Float {
	bi := u256ToBigInt(u)
	return new(big.Float).SetInt(bi)
}

// bigFloatToU256 floors the float to integer and returns uint256.Int
func bigFloatToU256(f *big.Float) *uint256.Int {
	if f == nil {
		return uint256.NewInt(0)
	}
	// floor the float: get integer part
	i := new(big.Int)
	f.Int(i) // Int sets i to the truncated integer part (toward zero)
	if i.Sign() < 0 {
		return uint256.NewInt(0)
	}
	u := uint256.NewInt(0)
	u.SetFromBig(i)
	return u
}

// minBigFloat: returns min(a,b)
func minBigFloat(a, b *big.Float) *big.Float {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

// ComputeBondingResult:
// - amountIn: 用户输入的交易代币总额（uint256）
// - currentRaisedInCurve: 当前已筹集到曲线中的交易代币（uint256）
// - currentSupply: 当前流通供应（uint256）
// - targetAmount: 筹集目标（uint256）
// - finalTokenSupply: 曲线最终供应上限（uint256）
// - FEE_BPS: 手续费，单位 basis points (e.g., 200 = 2.00%)
// - scaledCurveExponent: UD60x18 风格的 exponent（scaled by 1e18），即 solidity 中的 scaledCurveExponent
//
// 返回：fee, amountUsedForCurve, tokensToMint （均为 *uint256.Int），以及可能的 error
func ComputeBondingResult(
	amountIn *uint256.Int,
	currentRaisedInCurve *uint256.Int,
	circulatingSupply *uint256.Int,
	targetAmount *uint256.Int,
	finalTokenSupply *uint256.Int,
	scaledCurveExponent *uint256.Int, // UD60x18 scaled (1e18)
) (*uint256.Int, *uint256.Int, *uint256.Int, error) {
	currentSupply := circulatingSupply
	// Basic nil checks
	if amountIn == nil || currentRaisedInCurve == nil || currentSupply == nil || targetAmount == nil || finalTokenSupply == nil || scaledCurveExponent == nil {
		return nil, nil, nil, errors.New("nil input")
	}

	// Convert amountIn -> big.Float
	amountInF := u256ToBigFloat(amountIn)

	// 1) fee = amountIn * FEE_BPS / BPS_DENOMINATOR
	feeF := new(big.Float).Quo(
		new(big.Float).Mul(amountInF, new(big.Float).SetFloat64(float64(FEE_BPS))),
		new(big.Float).SetFloat64(float64(BPS_DENOMINATOR)),
	)
	feeU := bigFloatToU256(feeF) // floor

	// 2) tradingTokenForCurve = amountIn - fee
	tradingForCurveF := new(big.Float).Sub(amountInF, new(big.Float).SetInt(u256ToBigInt(feeU)))
	if tradingForCurveF.Cmp(big.NewFloat(0)) < 0 {
		// should not happen, but guard
		tradingForCurveF = big.NewFloat(0)
	}

	// Convert currentRaisedInCurve and targetAmount to big.Float
	currentRaisedInCurveF := u256ToBigFloat(currentRaisedInCurve)
	targetAmountF := u256ToBigFloat(targetAmount)

	// If targetAmount == 0 -> special handling: if any raised -> finalTokenSupply; but we still compute fee/used:
	if targetAmount.Cmp(uint256.NewInt(0)) == 0 {
		// If targetAmount == 0, convention: curve completed (no more mint) -> tokensToMint = 0
		// amountUsedForCurve = 0 (we don't put trading tokens into curve), but fee still taken
		zero := uint256.NewInt(0)
		return feeU, zero, zero, nil
	}

	// 3) Compute amount actually used for curve (no refunds). We cap tradingForCurve to remaining needed.
	remainingNeededF := new(big.Float).Sub(targetAmountF, currentRaisedInCurveF) // may be negative
	if remainingNeededF.Cmp(big.NewFloat(0)) <= 0 {
		// already reached target: no further mint
		zero := uint256.NewInt(0)
		return feeU, zero, zero, nil
	}

	amountUsedForCurveF := minBigFloat(tradingForCurveF, remainingNeededF)
	// If tradingForCurveF > remainingNeededF, we DO NOT refund; surplus stafys in contract (per your requirement).

	// 4) newTradingRaised = currentRaisedInCurve + amountUsedForCurve
	newTradingRaisedF := new(big.Float).Add(currentRaisedInCurveF, amountUsedForCurveF)

	// 5) compute targetSupply = finalTokenSupply * ( (newTradingRaised / targetAmount) ^ exponent )
	// Convert finalTokenSupply to big.Float
	finalSupplyF := u256ToBigFloat(finalTokenSupply)

	// ratio = newTradingRaised / targetAmount
	// Guard against division by zero earlier; targetAmount > 0 here
	ratioF := new(big.Float).Quo(newTradingRaisedF, targetAmountF)

	// Convert scaledCurveExponent (UD60x18) to float64 exponentReal
	// scaledCurveExponent is integer scaled by 1e18, so exponentReal = scaledCurveExponent / 1e18
	expScaledBI := u256ToBigInt(scaledCurveExponent)
	expScaledF := new(big.Float).SetInt(expScaledBI)
	expRealF := new(big.Float).Quo(expScaledF, new(big.Float).SetInt(UD60x18Scale))

	// Convert ratioF and exponent to float64 for math.Pow (practical)
	ratioF64, _ := ratioF.Float64()
	expRealF64, _ := expRealF.Float64()

	// Bound checks
	if ratioF64 < 0 {
		ratioF64 = 0
	}
	// If ratio >= 1 and exponentReal >= 0, pow is fine. If ratio==0 -> pow(0,exp)=0 (for exp>0)
	tokenRatioF64 := math.Pow(ratioF64, expRealF64)

	// finalTargetSupply = finalTokenSupply * tokenRatio
	finalTargetSupplyF := new(big.Float).Mul(finalSupplyF, new(big.Float).SetFloat64(tokenRatioF64))

	// 6) tokensToMint = max(0, finalTargetSupply - currentSupply)
	currentSupplyF := u256ToBigFloat(currentSupply)
	diffF := new(big.Float).Sub(finalTargetSupplyF, currentSupplyF)
	if diffF.Cmp(big.NewFloat(0)) <= 0 {
		zero := uint256.NewInt(0)
		// amountUsedForCurve may be zero or >0; return fee and amountUsedForCurve
		amountUsedU := bigFloatToU256(amountUsedForCurveF)
		return feeU, amountUsedU, zero, nil
	}

	tokensToMintU := bigFloatToU256(diffF)

	// final sanity cap: tokensToMint cannot exceed finalTokenSupply - currentSupply
	maxMintPotential := uint256.NewInt(0).Set(finalTokenSupply)
	maxMintPotential.Sub(maxMintPotential, currentSupply)
	if tokensToMintU.Cmp(maxMintPotential) > 0 {
		tokensToMintU = maxMintPotential
	}

	amountUsedU := bigFloatToU256(amountUsedForCurveF)
	return feeU, amountUsedU, tokensToMintU, nil
}

func SellBondingCurve(
	tokenAmount *uint256.Int, // _tokenAmount
	minTradingTokenOut *uint256.Int, // _minTradingTokenOut
	circulatingSupply *uint256.Int,
	totalRaisedBonding *uint256.Int,
	finalTokenSupply *uint256.Int,
	targetAmount *uint256.Int,
	scaledCurveExponent *uint256.Int,
) (fee, tradingTokenToUser, newTotalRaised *uint256.Int, err error) {

	zero := uint256.NewInt(0)

	if tokenAmount.Cmp(zero) == 0 {
		return nil, nil, nil, fmt.Errorf("TokenAmountMustBePositive")
	}

	if circulatingSupply.Cmp(tokenAmount) < 0 {
		return nil, nil, nil, fmt.Errorf("InsufficientTokenBalance")
	}

	// new supply = current - tokenAmount
	newSupply := uint256.NewInt(0).Set(circulatingSupply)
	newSupply.Sub(newSupply, tokenAmount)

	// required = f(newSupply)
	required, err := CalculateTradingTokenRequiredForSupplyFloat(
		newSupply,
		finalTokenSupply,
		targetAmount,
		scaledCurveExponent,
	)
	if err != nil {
		return nil, nil, nil, err
	}

	currRaised := uint256.NewInt(0).Set(totalRaisedBonding)

	if required.Cmp(currRaised) > 0 {
		diff := uint256.NewInt(0).Set(required)
		diff.Sub(diff, currRaised)

		if diff.Cmp(uint256.NewInt(1)) > 0 {
			return nil, nil, nil, fmt.Errorf("CurveReserveInsufficient")
		}
	}

	// tradingTokenToReturnGross = currRaised - required
	tradingTokenToReturnGross := uint256.NewInt(0).Set(currRaised)
	tradingTokenToReturnGross.Sub(tradingTokenToReturnGross, required)

	if tradingTokenToReturnGross.Cmp(zero) == 0 &&
		tokenAmount.Cmp(zero) > 0 && currRaised.Cmp(zero) > 0 {
		return nil, nil, nil, fmt.Errorf("CalculatedTradingTokenOutIsZero")
	}

	// fee = gross * FEE_BPS / 10000
	fee = uint256.NewInt(0).Set(tradingTokenToReturnGross)
	fee.Mul(fee, uint256.NewInt(uint64(FEE_BPS)))
	fee.Div(fee, uint256.NewInt(10000))

	tradingTokenToUser = uint256.NewInt(0).Set(tradingTokenToReturnGross)
	tradingTokenToUser.Sub(tradingTokenToUser, fee)

	if tradingTokenToUser.Cmp(minTradingTokenOut) < 0 {
		return nil, nil, nil, fmt.Errorf("SlippageProtectionTradingToken")
	}

	newTotalRaised = required

	return fee, tradingTokenToUser, newTotalRaised, nil
}

// CalculateTradingTokenRequiredForSupplyFloat
//
// input & output 采用 uint256.Int
// 中间使用 big.Float 保证小数精度
//
// 公式：
// tradingTokenRequired = targetAmount * ( (targetSupply / finalSupply) ^ (1/exponent) )
func CalculateTradingTokenRequiredForSupplyFloat(
	targetTokenSupply *uint256.Int, // _targetTokenSupply
	finalTokenSupply *uint256.Int, // finalTokenSupply
	targetAmount *uint256.Int, // targetAmount
	scaledCurveExponent *uint256.Int, // UD60x18
) (*uint256.Int, error) {

	zeroU := uint256.NewInt(0)

	// ---------- Solidity edge cases ----------
	if finalTokenSupply.Cmp(zeroU) == 0 {
		if targetTokenSupply.Cmp(zeroU) > 0 {
			return targetAmount, nil
		}
		return zeroU, nil
	}
	if targetTokenSupply.Cmp(zeroU) == 0 {
		return zeroU, nil
	}
	if targetTokenSupply.Cmp(finalTokenSupply) >= 0 {
		return targetAmount, nil
	}

	// ---------- Convert inputs to big.Float ----------
	tsF := new(big.Float).SetInt(u256ToBigInt(targetTokenSupply))
	fsF := new(big.Float).SetInt(u256ToBigInt(finalTokenSupply))
	taF := new(big.Float).SetInt(u256ToBigInt(targetAmount))

	// exponent = scaledCurveExponent / 1e18
	if scaledCurveExponent.Cmp(zeroU) == 0 {
		return nil, fmt.Errorf("InvalidCurveExponent(0)")
	}

	expScaledF := new(big.Float).SetInt(u256ToBigInt(scaledCurveExponent))
	oneE18 := new(big.Float).SetFloat64(1e18)
	exponentF := new(big.Float).Quo(expScaledF, oneE18)

	// exponentReal (float64)
	exponentReal, _ := exponentF.Float64()

	// inverseExponent = 1 / exponent
	if exponentReal == 0 {
		return nil, fmt.Errorf("InvalidCurveExponent(0)")
	}
	inverseExponent := 1.0 / exponentReal

	// ---------- ratio = targetSupply / finalSupply ----------
	ratioF := new(big.Float).Quo(tsF, fsF)
	ratio64, _ := ratioF.Float64()
	if ratio64 < 0 {
		ratio64 = 0
	}

	// ---------- power ----------
	powVal := math.Pow(ratio64, inverseExponent)

	// ---------- tradingTokenRequired = targetAmount * powVal ----------
	resultF := new(big.Float).Mul(taF, new(big.Float).SetFloat64(powVal))

	// convert back to uint256
	resU := bigFloatToU256(resultF)
	return resU, nil
}
