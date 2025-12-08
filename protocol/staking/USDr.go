package staking

import (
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
	"github.com/holiman/uint256"
)

var USDrABI, _ = abi.JSON(strings.NewReader(`[
  {
    "inputs": [],
    "name": "totalSupply",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "totalAssets",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [
      { "internalType": "address", "name": "account", "type": "address" }
    ],
    "name": "balanceOf",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "rate",
    "outputs": [
      { "internalType": "uint208", "name": "", "type": "uint208" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "lastUpdate",
    "outputs": [
      { "internalType": "uint40", "name": "", "type": "uint40" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
  "type": "function",
  "name": "deposit",
  "stateMutability": "nonpayable",
  "inputs": [
    {
      "name": "assets",
      "type": "uint256"
    },
    {
      "name": "receiver",
      "type": "address"
    }
  ],
  "outputs": [
    {
      "name": "shares",
      "type": "uint256"
    }
  ]
},
{
  "name": "redeem",
  "type": "function",
  "stateMutability": "nonpayable",
  "inputs": [
    {
      "name": "shares",
      "type": "uint256"
    },
    {
      "name": "receiver",
      "type": "address"
    },
    {
      "name": "owner",
      "type": "address"
    }
  ],
  "outputs": [
    {
      "name": "assets",
      "type": "uint256"
    }
  ]
}


]
`))

func (p *USDrProtocol) Supports(t token.Token) bool {
	return t.Equals(p.USDr) || t.Equals(p.SUSDr)
}

type USDrProtocol struct {
	protocol.BaseStatefulProtocol[USDrState]
	USDr  token.Token
	SUSDr token.Token
}

type USDrProtocolFactory struct {
	protocol.BaseFactory
	USDr     token.Token
	SUSDr    token.Token
	protocol *USDrProtocol
}

type USDrState struct {
	totalSupply *big.Int `json:"ts"`
	totalAssets *big.Int `json:"ta"`
	//withdraw合约需要的
	currentBalance *big.Int `json:"cb"`
	rate           *big.Int `json:"ra"`
	lastUpdate     *big.Int `json:"lu"`
}

func (f *USDrProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	fmt.Println(" Getting USDrProtocolFactory Protocols ")
	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if p.Supports(to) && p.Supports(from) {
		return []protocol.Protocol{p}
	}
	return nil
}

func (p *USDrProtocol) Calls() []*multicall.ContractCall {
	fmt.Println(" Creating USDrProtocol Calls function ")
	// 返回一个空的 ContractCall 指针切片
	mc := multicall.NewContract(p.Address(), &USDrABI)
	asset := multicall.NewContract(p.USDr.Address(), &USDrABI)

	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
		asset.Call("balanceOf", p.Address()),
		mc.Call("rate"),
		mc.Call("lastUpdate"),
	}

}

func (p *USDrProtocol) NormalizeState(raw any, blockNumber uint64) any {
	fmt.Println(" Normalizing USDr State ")
	raws := raw.([]any)
	return &USDrState{
		totalSupply:    raws[0].(*big.Int),
		totalAssets:    raws[1].(*big.Int),
		currentBalance: raws[2].(*big.Int),
		rate:           raws[3].(*big.Int),
		lastUpdate:     raws[4].(*big.Int),
	}
}

func NewUSDrProtocolFactory(ctx protocol.Context, name name.ProtocolName, proxy common.Address, USDr token.Token, SUSDr token.Token) protocol.Factory {
	fmt.Println(" Creating USDrProtocolFactory ")

	f := &USDrProtocolFactory{USDr: USDr, SUSDr: SUSDr}
	f.EnsureBaseFactory(ctx, proxy, name) //必须加，第二个参数是factory地址

	p := &USDrProtocol{USDr: USDr, SUSDr: SUSDr}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{proxy}, nil)

	p.EnsureBaseProtocol(f, proxy)
	p.Abi = &USDrABI
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true
	f.protocol = p

	return f
}

// compute的标准格式
func (p *USDrProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	fmt.Println(" Creating USDrProtocol Compute function ")

	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		now := big.NewInt(time.Now().Unix())
		exp := new(big.Int).Sub(now, state.lastUpdate)

		newTotalAssets := ComputeUpdatedAssets(
			uint256.MustFromBig(state.totalAssets),
			uint256.MustFromBig(exp),
			uint256.MustFromBig(state.rate),
		)

		if p.USDr.Equals(from) && (p.SUSDr.Equals(to)) {

			out256 := ConvertToShares(
				uint256.MustFromBig(input),
				newTotalAssets,
				uint256.MustFromBig(state.totalSupply),
				uint256.NewInt(0),
			)

			output = out256.ToBig()

		} else if p.SUSDr.Equals(from) && p.USDr.Equals(to) {
			out256 := ConvertToAssets(
				uint256.MustFromBig(input),
				uint256.MustFromBig(state.totalSupply),
				newTotalAssets,
				uint256.NewInt(0),
			)
			output = out256.ToBig()

		}
		return output, gas, nil
	}
}

func (p *USDrProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	fmt.Println(" Creating USDrProtocol BuildCalls function ")
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	receiver := p.Receiver(b, args)

	var call openocean.IOpenOceanCallerCallDescription
	var data []byte
	fmt.Print("from is", from.Address(), " to is ", to.Address())
	if p.USDr.Equals(from) && p.SUSDr.Equals(to) {

		data, _ = p.Abi.Pack("deposit", amount, receiver)
		call = b.BuildCallWithTarget(data, p.Address())

	} else if p.SUSDr.Equals(from) && p.USDr.Equals(to) {

		data, _ = p.Abi.Pack("redeem", amount, receiver, receiver)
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

var (
	BASE_27      = new(uint256.Int).Exp(uint256.NewInt(10), uint256.NewInt(27))
	HALF_BASE_27 = new(uint256.Int).Div(BASE_27, uint256.NewInt(2))
)

func ComputeUpdatedAssets(currentBalance, exp, rate *uint256.Int) *uint256.Int {
	// if (exp == 0 || rate == 0) return currentBalance
	if exp.IsZero() || rate.IsZero() {
		return new(uint256.Int).Set(currentBalance)
	}

	// expMinusOne = exp - 1
	expMinusOne := new(uint256.Int).Sub(exp, uint256.NewInt(1))

	// expMinusTwo = exp > 2 ? exp - 2 : 0
	expMinusTwo := uint256.NewInt(0)
	if exp.Cmp(uint256.NewInt(2)) > 0 {
		expMinusTwo = new(uint256.Int).Sub(exp, uint256.NewInt(2))
	}

	// basePowerTwo = (rate^2 + HALF) / BASE
	rateSquared := new(uint256.Int).Mul(rate, rate)
	basePowerTwo := new(uint256.Int)
	basePowerTwo.Add(rateSquared, HALF_BASE_27)
	basePowerTwo.Div(basePowerTwo, BASE_27)

	// basePowerThree = (basePowerTwo * rate + HALF) / BASE
	tmpMul := new(uint256.Int).Mul(basePowerTwo, rate)
	basePowerThree := new(uint256.Int)
	basePowerThree.Add(tmpMul, HALF_BASE_27)
	basePowerThree.Div(basePowerThree, BASE_27)

	// secondTerm = (exp * expMinusOne * basePowerTwo) / 2
	secondTerm := new(uint256.Int).Mul(exp, expMinusOne)
	secondTerm.Mul(secondTerm, basePowerTwo)
	secondTerm.Div(secondTerm, uint256.NewInt(2))

	// thirdTerm = (exp * expMinusOne * expMinusTwo * basePowerThree) / 6
	thirdTerm := new(uint256.Int).Mul(exp, expMinusOne)
	thirdTerm.Mul(thirdTerm, expMinusTwo)
	thirdTerm.Mul(thirdTerm, basePowerThree)
	thirdTerm.Div(thirdTerm, uint256.NewInt(6))

	// numerator = BASE + rate*exp + secondTerm + thirdTerm
	numerator := new(uint256.Int).Set(BASE_27)
	rateExp := new(uint256.Int).Mul(rate, exp)
	numerator.Add(numerator, rateExp)
	numerator.Add(numerator, secondTerm)
	numerator.Add(numerator, thirdTerm)

	// return (currentBalance * numerator) / BASE
	result := new(uint256.Int).Mul(currentBalance, numerator)
	result.Div(result, BASE_27)

	return result
}

// ===============================
// 常量全部改为 uint256
// ===============================

var (
	ZERO     = uint256.NewInt(0)
	ONE      = uint256.NewInt(1)
	TWO      = uint256.NewInt(2)
	THREE    = uint256.NewInt(3)
	SIX      = uint256.NewInt(6)
	EIGHTEEN = uint256.NewInt(18)

	TWO256     = new(uint256.Int).Lsh(ONE, 256)
	TWO256MASK = new(uint256.Int).Sub(TWO256, ONE)

	BASE_18 = func() *uint256.Int {
		x := uint256.NewInt(10)
		return new(uint256.Int).Exp(x, EIGHTEEN)
	}()
)

// ===============================
// ConvertToShares (全部 uint256)
// ===============================

func ConvertToShares(
	assets *uint256.Int,
	newTotalAssets *uint256.Int,
	supply *uint256.Int,
	rounding *uint256.Int,
) *uint256.Int {

	// if assets == 0 || supply == 0
	if assets.IsZero() || supply.IsZero() {
		return mulDivRounded(
			assets,
			BASE_18,
			BASE_18,
			rounding,
		)
	}

	return mulDivRounded(assets, supply, newTotalAssets, rounding)
}

func ConvertToAssets(
	shares *uint256.Int,
	newTotalAssets *uint256.Int,
	supply *uint256.Int,
	rounding *uint256.Int,
) *uint256.Int {

	// if assets == 0 || supply == 0
	if shares.IsZero() || shares.IsZero() {
		return mulDivRounded(
			shares,
			BASE_18,
			BASE_18,
			rounding,
		)
	}

	return mulDivRounded(shares, newTotalAssets, supply, rounding)
}

// ===============================
// mulDivRounded
// ===============================

func mulDivRounded(x, y, denominator *uint256.Int, rounding *uint256.Int) *uint256.Int {
	d := new(uint256.Int).Set(denominator)
	result := mulDiv512(x, y, d)

	// rounding % 2 == 1 ?
	if unsignedRoundsUp(rounding).Eq(ONE) {
		if mulmod(x, y, denominator).Gt(ZERO) {
			result = new(uint256.Int).Add(result, ONE)
		}
	}

	return result
}

// ===============================
// unsignedRoundsUp = rounding % 2 == 1
// ===============================

func unsignedRoundsUp(rounding *uint256.Int) *uint256.Int {
	m := new(uint256.Int)
	m.Mod(rounding, TWO)

	if m.Eq(ONE) {
		return ONE
	}
	return ZERO
}

// ===============================
// mulmod(a * b % mod)
// ===============================

func mulmod(a, b, mod *uint256.Int) *uint256.Int {
	t := new(uint256.Int).Mul(a, b)
	return t.Mod(t, mod)
}

// ===============================
// 512-bit mul （uint256 版本）
// ===============================

func mul512(a, b *uint256.Int) (high, low *uint256.Int) {
	tmp := new(uint256.Int).Mul(a, b)
	high = new(uint256.Int).Rsh(tmp, 256)
	low = new(uint256.Int).And(tmp, TWO256MASK)
	return
}

// ===============================
// flipTwos
// ===============================

func flipTwos(twos *uint256.Int) *uint256.Int {
	if twos.IsZero() {
		return ONE
	}
	return new(uint256.Int).Div(TWO256, twos)
}

// ===============================
// 求 mod inverse mod 2^256
// ===============================

func modInverse2To256(d *uint256.Int) *uint256.Int {
	// inv = (3*d) XOR 2
	inv := new(uint256.Int).Xor(
		new(uint256.Int).Mul(d, THREE),
		TWO,
	)

	// Newton 迭代 6 次
	for i := 0; i < 6; i++ {
		t := new(uint256.Int).Mul(d, inv)
		t.And(t, TWO256MASK)

		twoMinus := new(uint256.Int).Sub(TWO, t)
		twoMinus.And(twoMinus, TWO256MASK)

		inv.Mul(inv, twoMinus)
		inv.And(inv, TWO256MASK)
	}

	return inv
}

// ===============================
// mulDiv512 (完整 uint256 版)
// ===============================

func mulDiv512(x, y, denominator *uint256.Int) *uint256.Int {
	high, low := mul512(x, y)

	// (high == 0) → 256 bit 除法
	if high.IsZero() {
		return new(uint256.Int).Div(low, denominator)
	}

	if denominator.Lt(high) {
		panic("mulDiv512 overflow")
	}

	remainder := mulmod(x, y, denominator)

	if remainder.Gt(low) {
		high.Sub(high, ONE)
	}
	low.Sub(low, remainder)

	twos := new(uint256.Int).And(denominator, new(uint256.Int).Neg(denominator))

	denominator.Div(denominator, twos)
	low.Div(low, twos)
	twos = flipTwos(twos)

	low.Or(low, new(uint256.Int).Mul(high, twos))

	inv := modInverse2To256(denominator)

	result := new(uint256.Int).Mul(low, inv)
	result.And(result, TWO256MASK)

	return result
}
