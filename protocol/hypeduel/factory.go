package hypeduel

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
	TokenE = "0x87a88514d1f0042fACE629a3A76fe9BC8dc7e720"
)

func (p *HypeduelProtocol) Supports(t token.Token) bool {
	addr := t.Address().String()

	return addr == p.B3.Address().String() ||
		addr == TokenA ||
		addr == TokenB ||
		addr == TokenC ||
		addr == TokenD ||
		addr == TokenE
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
	CurrentRaisedInCurve *big.Int `json:"cri"`
	CirculatingSupply    *big.Int `json:"cs"`
	TargetAmount         *big.Int `json:"ta"`
	FinalTokenSupply     *big.Int `json:"fts"`
	ScaledCurveExponent  *big.Int `json:"sce"`

	TotalRaisedBonding *big.Int `json:"trb"`
}

func (f *HypeduelProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {

	var asset token.Token
	if from.Equals(f.B3) {
		asset = to
	} else {
		asset = from
	}
	if p, ok := f.protocols[asset.Address()]; ok {
		return []protocol.Protocol{p}
	}
	return nil
}

func (p *HypeduelProtocol) Calls() []*multicall.ContractCall {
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
	raws := raw.([]any)
	return &HypeduelState{
		CurrentRaisedInCurve: raws[0].(*big.Int),
		CirculatingSupply:    raws[1].(*big.Int),
		TargetAmount:         raws[2].(*big.Int),
		FinalTokenSupply:     raws[3].(*big.Int),
		ScaledCurveExponent:  raws[4].(*big.Int),
		TotalRaisedBonding:   raws[5].(*big.Int),
	}
}

func NewHypeduelProtocolFactory(ctx protocol.Context, name name.ProtocolName, Hypeduel common.Address, asset token.Token, B3 token.Token) *HypeduelProtocolFactory {

	f := &HypeduelProtocolFactory{B3: B3, protocols: make(map[common.Address]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, Hypeduel, name)

	return f
}

func (f *HypeduelProtocolFactory) Add(module token.Token) *HypeduelProtocolFactory {
	p := &HypeduelProtocol{asset: module, B3: f.B3}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{module.Address()}, p.ProcessLog)

	p.LogSubscriberConfig.Transfers = []token.Token{module, f.B3}
	p.EnsureBaseProtocol(f, module.Address())
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true

	f.protocols[module.Address()] = p
	return f

}

func (p *HypeduelProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {

	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int

		if p.B3.Equals(from) && (p.asset.Equals(to)) {
			_, _, out256, _ := ComputeBondingResult(
				uint256.MustFromBig(input),
				uint256.MustFromBig(state.CurrentRaisedInCurve),
				uint256.MustFromBig(state.CirculatingSupply),
				uint256.MustFromBig(state.TargetAmount),
				uint256.MustFromBig(state.FinalTokenSupply),
				uint256.MustFromBig(state.ScaledCurveExponent), // UD60x18 scaled (1e18)
			)
			output = out256.ToBig()

		} else if p.asset.Equals(from) && p.B3.Equals(to) {
			_, out256, _, _ := SellBondingCurve(uint256.MustFromBig(input),
				uint256.NewInt(0),
				uint256.MustFromBig(state.CirculatingSupply),
				uint256.MustFromBig(state.TotalRaisedBonding),
				uint256.MustFromBig(state.FinalTokenSupply),
				uint256.MustFromBig(state.TargetAmount),
				uint256.MustFromBig(state.ScaledCurveExponent), // UD60x18 scaled (1e18)
			)
			output = out256.ToBig()
		}
		return output, gas, nil
	}
}

func (p *HypeduelProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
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
	required, err := CalculateTradingTokenRequiredForSupply(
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
			return nil, uint256.NewInt(0), nil, nil}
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

func CalculateTradingTokenRequiredForSupply(
	targetTokenSupply *uint256.Int,   // _targetTokenSupply
	finalTokenSupply *uint256.Int,    // finalTokenSupply
	targetAmount *uint256.Int,        // targetAmount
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

	if scaledCurveExponent.Cmp(zeroU) == 0 {
		return nil, fmt.Errorf("InvalidCurveExponent(0)")
	}

	// ---------- H. Convert to big.Float ----------
	tsF := new(big.Float).SetInt(u256ToBigInt(targetTokenSupply))
	fsF := new(big.Float).SetInt(u256ToBigInt(finalTokenSupply))
	taF := new(big.Float).SetInt(u256ToBigInt(targetAmount))

	// ---------- K. ratio = S_target / S_final ----------
	ratioF := new(big.Float).Quo(tsF, fsF)
	ratio64, _ := ratioF.Float64()
	if ratio64 < 0 {
		ratio64 = 0
	}

	// ---------- L. oneE18 ----------
	oneE18 := new(big.Float).SetFloat64(1e18)

	// ---------- M. scaledCurveExponent (float) ----------
	expScaledF := new(big.Float).SetInt(u256ToBigInt(scaledCurveExponent))

	// ---------- N. inverseExponent = 1e18 / scaledCurveExponent ----------
	inverseExponentF := new(big.Float).Quo(oneE18, expScaledF)
	inverseExponent64, _ := inverseExponentF.Float64()


	if inverseExponent64 <= 0 {
		return nil, fmt.Errorf("InvalidCurveExponent(%s)", scaledCurveExponent.String())
	}

	// ---------- O. powVal ----------
	powVal := math.Pow(ratio64, inverseExponent64)

	// ---------- P. resultF = targetAmount * powVal ----------
	resultF := new(big.Float).Mul(taF, new(big.Float).SetFloat64(powVal))

	// ---------- Q. result uint256 ----------
	resU := bigFloatToU256(resultF)

	return resU, nil
}
