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

var aprMonABI, _ = abi.JSON(strings.NewReader(`[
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
    "name": "burnableShares",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "totalPendingDeposit",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "totalStaked",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "rebalanceInProgress",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "midUpdateAdjustment",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "latestUpdateBlockNumber",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
    "inputs": [],
    "name": "epochLength",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
{
    "inputs": [],
    "name": "rewardsDistributing",
    "outputs": [
      { "internalType": "uint256", "name": "", "type": "uint256" }
    ],
    "stateMutability": "view",
    "type": "function"
  },
  {
  "inputs": [
    {
      "internalType": "uint256",
      "name": "assets",
      "type": "uint256"
    },
    {
      "internalType": "address",
      "name": "receiver",
      "type": "address"
    }
  ],
  "name": "deposit",
  "outputs": [
    {
      "internalType": "uint256",
      "name": "shares",
      "type": "uint256"
    }
  ],
  "stateMutability": "payable",
  "type": "function"
}

]
`))

type aPrioriProtocol struct {
	protocol.BaseStatefulProtocol[aPrioriState]
	aprMON token.Token
	Mon    token.Token
}

type aPrioriProtocolFactory struct {
	protocol.BaseFactory
	aprMON   token.Token
	Mon      token.Token
	protocol *aPrioriProtocol
}

type aPrioriState struct {
	TotalSupply             *big.Int `json:"ts"`
	BurnableShares          *big.Int `json:"bs"`
	TotalPendingDeposit     *big.Int `json:"pd"`
	TotalStaked             *big.Int `json:"st"`
	RebalanceInProgress     *big.Int `json:"rp"`
	MidUpdateAdjustment     *big.Int `json:"ma"`
	LatestUpdateBlockNumber *big.Int `json:"lb"`
	EpochLength             *big.Int `json:"el"`
	RewardsDistributing     *big.Int `json:"rd"`
}

func (f *aPrioriProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {

	if from.Equals(to) {
		return nil
	}
	p := f.protocol
	if (from.Equals(f.aprMON) && to.Equals(f.Mon)) || (from.Equals(f.Mon) && to.Equals(f.aprMON)) {
		return []protocol.Protocol{p}
	}
	return nil
}

func (p *aPrioriProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), &aprMonABI)

	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("burnableShares"),
		mc.Call("totalPendingDeposit"),
		mc.Call("totalStaked"),
		mc.Call("rebalanceInProgress"),
		mc.Call("midUpdateAdjustment"),
		mc.Call("latestUpdateBlockNumber"),
		mc.Call("epochLength"),
		mc.Call("rewardsDistributing"),
	}
}

func (p *aPrioriProtocol) NormalizeState(raw any, blockNumber uint64) any {

	raws := raw.([]any)
	st := &aPrioriState{
		TotalSupply:             raws[0].(*big.Int),
		BurnableShares:          raws[1].(*big.Int),
		TotalPendingDeposit:     raws[2].(*big.Int),
		TotalStaked:             raws[3].(*big.Int),
		RebalanceInProgress:     raws[4].(*big.Int),
		MidUpdateAdjustment:     raws[5].(*big.Int),
		LatestUpdateBlockNumber: raws[6].(*big.Int),
		EpochLength:             raws[7].(*big.Int),
		RewardsDistributing:     raws[8].(*big.Int),
	}
	return st
}

func NewaPrioriProtocolFactory(ctx protocol.Context, name name.ProtocolName, aprMON token.Token, Mon token.Token, proxy common.Address) protocol.Factory {
	
	f := &aPrioriProtocolFactory{aprMON: aprMON, Mon: Mon}
	f.EnsureBaseFactory(ctx, proxy, name)
	p := &aPrioriProtocol{aprMON: aprMON, Mon: Mon}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{proxy}, nil)

	p.EnsureBaseProtocol(f, proxy)
	p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(time.Minute)
	p.Flgs.Sendable = true
	f.protocol = p
	return f
}

func (p *aPrioriProtocol) Supports(t token.Token) bool {
	return p.aprMON.Equals(t) || p.Mon.Equals(t)
}

func (p *aPrioriProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	gas := big.NewInt(250_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		bn := new(big.Int).SetUint64(blockNumber)
		if from.Equals(p.Mon) && to.Equals(p.aprMON) {
			output = convertToShares(
				uint256.MustFromBig(input),
				uint256.NewInt(0),
				uint256.MustFromBig(state.TotalSupply),
				uint256.MustFromBig(state.BurnableShares),
				uint256.MustFromBig(state.TotalPendingDeposit),
				uint256.MustFromBig(state.TotalStaked),
				uint256.MustFromBig(state.RebalanceInProgress),
				uint256.MustFromBig(state.MidUpdateAdjustment),
				uint256.MustFromBig(state.RewardsDistributing),
				uint256.MustFromBig(state.LatestUpdateBlockNumber),
				uint256.MustFromBig(state.EpochLength),
				uint256.MustFromBig(bn),
			).ToBig()

		}

		return output, gas, nil
	}
}

func (p *aPrioriProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	// num1 := big.NewInt(1)
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var call openocean.IOpenOceanCallerCallDescription
	var data []byte
	receiver := p.Receiver(b, args)

	data, _ = aprMonABI.Pack("deposit", amount, receiver)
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

type Rounding uint8

const (
	RoundDown Rounding = 0
	RoundUp   Rounding = 1
)

func MulDivRounding(x, y, denominator *uint256.Int, rounding Rounding) *uint256.Int {
	base := MulDiv(x, y, denominator)

	// mulmod(x, y, denominator) > 0 ?
	r := mulmod(x, y, denominator)
	needAdd := (rounding == RoundUp) && !r.IsZero()

	if needAdd {
		var one uint256.Int
		one.SetUint64(1)
		var out uint256.Int
		out.Add(base, &one)
		return &out
	}

	return base
}

var (
	two256 = new(big.Int).Lsh(big.NewInt(1), 256) // 2^256
	max256 = new(big.Int).Sub(two256, big.NewInt(1))
)

func MulDiv(x, y, denom *uint256.Int) *uint256.Int {
	if denom.IsZero() {
		panic("division by zero")
	}

	// Convert to big.Int for 512-bit precision
	xb := x.ToBig()
	yb := y.ToBig()
	db := denom.ToBig()

	// 512-bit product
	var prod big.Int
	prod.Mul(xb, yb) // full 512-bit result

	// prod0 = prod mod 2^256
	prod0 := new(big.Int).And(&prod, max256)

	// prod1 = prod >> 256
	prod1 := new(big.Int).Rsh(&prod, 256)

	// If high bits = 0 → normal 256bit divide
	if prod1.Sign() == 0 {
		var out big.Int
		out.Div(prod0, db)
		r, _ := uint256.FromBig(&out)
		return r
	}

	// denom <= prod1 → overflow
	if db.Cmp(prod1) <= 0 {
		panic("mulDiv overflow")
	}

	// Remainder = (x*y) % denom
	var rem big.Int
	rem.Mod(&prod, db)

	// Subtract remainder from 512-bit number
	prod.Sub(&prod, &rem)

	// Now prod is exactly divisible by denom
	var res big.Int
	res.Div(&prod, db)

	// Convert to uint256
	out, _ := uint256.FromBig(&res)
	return out
}

// Rounding enum (only Floor needed)

// convertToShares (internal)
func convertToShares(
	assets *uint256.Int,
	rounding *uint256.Int,
	totalSupply *uint256.Int,
	burnableShares *uint256.Int,
	totalPendingDeposit *uint256.Int,
	totalStaked *uint256.Int,
	rebalanceInProgress *uint256.Int,
	midUpdateAdjustment *uint256.Int,
	rewardsDistributing *uint256.Int,
	latestUpdateBlockNumber *uint256.Int,
	epochLength *uint256.Int,
	currentBlockNumber *uint256.Int,
) *uint256.Int {

	redeemableShares := new(uint256.Int).Sub(totalSupply, burnableShares)

	// if redeemableShares == 0 return assets
	if redeemableShares.IsZero() {
		return new(uint256.Int).Set(assets)
	}

	ta := totalAssets(
		totalPendingDeposit,
		totalStaked,
		rebalanceInProgress,
		midUpdateAdjustment,
		rewardsDistributing,
		latestUpdateBlockNumber,
		epochLength,
		currentBlockNumber,
	)

	if ta.IsZero() {
		panic("TotalAssetsIsZero")
	}

	return MulDivRounding(assets, redeemableShares, ta, RoundDown)
}

// totalAssets
func totalAssets(
	totalPendingDeposit *uint256.Int,
	totalStaked *uint256.Int,
	rebalanceInProgress *uint256.Int,
	midUpdateAdjustment *uint256.Int,
	rewardsDistributing *uint256.Int,
	latestUpdateBlockNumber *uint256.Int,
	epochLength *uint256.Int,
	currentBlockNumber *uint256.Int,
) *uint256.Int {

	lockedRewards := calculateLockedRewards(
		rewardsDistributing,
		latestUpdateBlockNumber,
		epochLength,
		currentBlockNumber,
	)

	r := new(uint256.Int)
	r.Add(totalPendingDeposit, totalStaked)
	r.Add(r, rebalanceInProgress)
	r.Sub(r, midUpdateAdjustment)
	r.Sub(r, lockedRewards)
	return r
}

func calculateLockedRewards(
	rewardsDistributing *uint256.Int,
	latestUpdateBlockNumber *uint256.Int,
	epochLength *uint256.Int,
	currentBlockNumber *uint256.Int,
) *uint256.Int {

	elapsed := new(uint256.Int).Sub(currentBlockNumber, latestUpdateBlockNumber)

	// if elapsed >= epochLength or rewardsDistributing == 0 => return 0
	if elapsed.Cmp(epochLength) >= 0 || rewardsDistributing.IsZero() {
		return uint256.NewInt(0)
	}

	oneE18 := new(uint256.Int).Mul(uint256.NewInt(1_000_000_000_000_000_000), uint256.NewInt(1)) // 1e18

	// tmp = elapsed.mulDiv(1e18, epochLength)
	tmp := MulDivRounding(elapsed, oneE18, epochLength, RoundDown)

	lockedRatio := new(uint256.Int).Sub(oneE18, tmp)

	// return rewardsDistributing.mulDiv(lockedRatio, 1e18)
	return MulDivRounding(rewardsDistributing, lockedRatio, oneE18, RoundDown)
}
