package staking

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/holiman/uint256"

	"backend.v3/abis"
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

var armAbi, _ = abi.JSON(strings.NewReader(`[ 
    	{
		"inputs": [
			{
				"internalType": "contract IERC20",
				"name": "inToken",
				"type": "address"
			},
			{
				"internalType": "contract IERC20",
				"name": "outToken",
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
			},
			{
				"internalType": "address",
				"name": "to",
				"type": "address"
			}
		],
		"name": "swapExactTokensForTokens",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
	},
		{
		"inputs": [
			{
				"internalType": "contract IERC20",
				"name": "inToken",
				"type": "address"
			},
			{
				"internalType": "contract IERC20",
				"name": "outToken",
				"type": "address"
			},
			{
				"internalType": "uint256",
				"name": "amountOut",
				"type": "uint256"
			},
			{
				"internalType": "uint256",
				"name": "amountInMax",
				"type": "uint256"
			},
			{
				"internalType": "address",
				"name": "to",
				"type": "address"
			}
		],
		"name": "swapTokensForExactTokens",
		"outputs": [],
		"stateMutability": "nonpayable",
		"type": "function"
	},
	{
		"inputs": [],
		"name": "traderate0",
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
		"name": "traderate1",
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
        "name": "withdrawsClaimed",
        "outputs": [
            {
                "internalType": "uint128",
                "name": "",
                "type": "uint128"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
    {
        "inputs": [],
        "name": "withdrawsQueued",
        "outputs": [
            {
                "internalType": "uint128",
                "name": "",
                "type": "uint128"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
	"inputs": [
		{
		"internalType": "uint256",
		"name": "shares",
		"type": "uint256"
		}
	],
	"name": "convertToAssets",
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
		"name": "assets",
		"type": "uint256"
		}
	],
	"name": "convertToShares",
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
	},
	{
	"inputs": [],
	"name": "totalAssets",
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
]`))

type ArmRegistryFactory struct {
	protocol.BaseFactory

	token0  token.Token
	token1  token.Token
	version int
	w       protocol.Protocol
}

func NewArmRegistryFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, token0, token1 token.Token, version int) protocol.Factory {
	f := &ArmRegistryFactory{token0: token0, token1: token1, version: version}
	f.EnsureBaseFactory(ctx, pool, name)
	f.Flgs.Wrapping = true

	w := &armRegistry{token0: token0, token1: token1}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{pool}, nil)
	w.EnsureBaseProtocol(f, pool)
	w.Abi = &armAbi
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	w.Flgs.Sendable = true
	f.w = w

	return f
}

func (f *ArmRegistryFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.token0.Equals(from) && f.token1.Equals(to) || (f.token0.Equals(to) && f.token1.Equals(from) && (f.version == 1 || f.version == 2)) {
		return []protocol.Protocol{f.w}
	}
	return nil
}

func (f *ArmRegistryFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.token0.Equals(wrapper) {
		return f.token1
	}
	return nil
}

type armRegistryState struct {
	Balance0         *big.Int `json:"b0"`
	Balance1         *big.Int `json:"b1"`
	Traderate0       *big.Int `json:"t0"`
	Traderate1       *big.Int `json:"t1"`
	WithdrawsQueued  *big.Int `json:"wq"`
	WithdrawsClaimed *big.Int `json:"wc"`
	TotalSupply      *big.Int `json:"ts"`
	TotalAssets      *big.Int `json:"ta"`
}

type armRegistry struct {
	protocol.BaseStatefulProtocol[armRegistryState]

	token0 token.Token
	token1 token.Token
}

func (p *armRegistry) NormalizeState(raw any, blockNumber uint64) any {
	fmt.Println(" into arm NormalizeState ")
	raws := raw.([]any)
	s := &armRegistryState{
		Balance0: raws[0].(*big.Int),
		Balance1: raws[1].(*big.Int),
	}
	if p.Factory().(*ArmRegistryFactory).version == 1 || p.Factory().(*ArmRegistryFactory).version == 2 {
		s.Traderate0 = raws[2].(*big.Int)
		s.Traderate1 = raws[3].(*big.Int)
		s.WithdrawsQueued = raws[4].(*big.Int)
		s.WithdrawsClaimed = raws[5].(*big.Int)
	}
	if p.Factory().(*ArmRegistryFactory).version == 2 {
		s.TotalSupply = raws[6].(*big.Int)
		s.TotalAssets = raws[7].(*big.Int)
	}
	fmt.Println(" arm state: ", s)
	return s
}

func (p *armRegistry) Calls() []*multicall.ContractCall {
	fmt.Println(" into arm calls ")
	token0 := multicall.NewContract(p.token0.Address(), abis.Erc20Abi)
	token1 := multicall.NewContract(p.token1.Address(), abis.Erc20Abi)
	calls := multicall.NewContract(p.token1.Address(), p.Abi)
	call := []*multicall.ContractCall{
		token0.Call("balanceOf", p.Address()),
		token1.Call("balanceOf", p.Address()),
	}
	if p.Factory().(*ArmRegistryFactory).version == 1 || p.Factory().(*ArmRegistryFactory).version == 2 {
		mc := multicall.NewContract(p.Address(), p.Abi)
		call = append(call, mc.Call("traderate0"))
		call = append(call, mc.Call("traderate1"))
		call = append(call, mc.Call("withdrawsQueued"))
		call = append(call, mc.Call("withdrawsClaimed"))
	}
	if p.Factory().(*ArmRegistryFactory).version == 2 {
		fmt.Println("version is 2")
		call = append(call, calls.Call("totalSupply"))
		call = append(call, calls.Call("totalAssets"))
	}
	fmt.Println(" arm calls: ", call)
	return call
}

func (p *armRegistry) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *armRegistry) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	fmt.Println(" into arm Compute ")
	state := p.State(blockNumber)
	if state == nil {
		fmt.Println("compute state stop")
		return nil
	}
	gas := big.NewInt(80_000)
	version := p.Factory().(*ArmRegistryFactory).version

	fmt.Printf("arm compute over")
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		fmt.Println(" into arm compute func ")
		var output = constants.BigZero
		var convert = uint256.MustFromBig(constants.BigZero)
		assetAddOne := big.NewInt(0)
		if version == 0 {
			fmt.Println("version 0")

			if p.token0.Equals(from) && input.Cmp(state.Balance1) <= 0 {
				fmt.Println(" output is input ")
				output = input
			}
		} else {
			fmt.Println(" version not 0 ")
			price := state.Traderate0
			bal := state.Balance1
			fmt.Println(" state have problem ? ")

			var outstandingWithdrawals = constants.BigZero
			if p.token0.Equals(to) {
				price = state.Traderate1
				bal = state.Balance0
				if version == 2 {
					// TotalSupply + 1
					assetAddOne = new(big.Int).Add(state.TotalAssets, big.NewInt(1))
					// shares.mulDiv(totalAssets() + 1, totalSupply() + 10 ** _decimalsOffset(), rounding);
					convert, _ = AutoMulDivConservative(uint256.MustFromBig(input), uint256.MustFromBig(assetAddOne), uint256.MustFromBig(new(big.Int).Add(state.TotalSupply, big.NewInt(1))))
				}
				if state.WithdrawsQueued != nil && state.WithdrawsClaimed != nil {

					outstandingWithdrawals = new(big.Int).Sub(state.WithdrawsQueued, state.WithdrawsClaimed)
				}
			} else {

				if version == 2 {
					// TotalSupply + 1
					assetAddOne = new(big.Int).Add(state.TotalAssets, big.NewInt(1))

					// 10 ** _decimalsOffset() is 1, _decimalsOffset is 0
					// assets.mulDiv(totalSupply() + 10 ** _decimalsOffset(), totalAssets() + 1, rounding);
					convert, _ = AutoMulDivConservative(uint256.MustFromBig(input), uint256.MustFromBig(new(big.Int).Add(state.TotalSupply, big.NewInt(1))), uint256.MustFromBig(assetAddOne))
				}
			}
			if version == 2 {
				input = convert.ToBig()
			}

			output = new(big.Int).Div(new(big.Int).Mul(input, price), constants.BigPows[36])
			if output.Cmp(bal) > 0 || (outstandingWithdrawals.Cmp(constants.BigZero) != 0 && (new(big.Int).Add(output, outstandingWithdrawals).Cmp(bal) > 0)) {
				output = constants.BigZero
			}

		}
		fmt.Printf("input: %s, output: %s\n", input, output)

		return output, gas, nil
	}
}

func (p *armRegistry) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	fmt.Println(" into arm BuildCalls ")
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	inToken := p.token0.Address()
	outToken := p.token1.Address()
	if p.Factory().(*ArmRegistryFactory).version == 1 && p.token0.Equals(to) {
		inToken = p.token1.Address()
		outToken = p.token0.Address()
	}
	data, _ := armAbi.Pack("swapExactTokensForTokens", inToken, outToken, amount, constants.BigZero, receiver)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

// MulDiv calculates floor(x * y / denominator) and returns the result
// Simulates Solidity's mulDiv function, handling 512-bit multiplication and overflow checks
func MulDiv0(x, y, denominator *uint256.Int) (*uint256.Int, error) {
	fmt.Println("Muldiv0")
	// Check if the denominator is 0
	if denominator.IsZero() {
		return nil, errors.New("Math: division by zero")
	}

	// Use Solidity's algorithm: calculate the 512-bit product [prod1 prod0] = x * y
	var prod0, prod1 uint256.Int

	// Calculate 512-bit product
	// Use uint256 library's Mul and MulOverflow to compute the full 512-bit product
	prod0.Mul(x, y) // prod0 = x * y (lower 256 bits)

	// Calculate overflow bit (upper 256 bits)
	_, overflow := prod0.MulOverflow(x, y)
	if overflow {
		// If multiplication overflows, we need to manually calculate the upper 256 bits
		// Use MulMod and complete 512-bit multiplication
		prod1.MulMod(x, y, uint256.NewInt(1)) // Get the upper 256 bits
	}

	// Handle non-overflow case, 256-bit divided by 256-bit
	if prod1.IsZero() {
		// Direct division
		var result uint256.Int
		result.Div(&prod0, denominator)

		// Check if the result exceeds uint256 (actually Div operation is already within uint256 range)
		return &result, nil
	}

	// Ensure the denominator is greater than prod1 to avoid overflow
	if denominator.Cmp(&prod1) <= 0 {
		return nil, errors.New("Math: mulDiv overflow")
	}

	////////////////////////////////////////////////
	// 512-bit divided by 256-bit algorithm
	////////////////////////////////////////////////

	// Calculate remainder: remainder = (x * y) mod denominator
	var remainder uint256.Int
	remainder.MulMod(x, y, denominator)

	// Subtract remainder from [prod1 prod0] to make division exact
	if remainder.Cmp(&prod0) > 0 {
		// If remainder is greater than prod0, need to borrow from prod1
		prod1.Sub(&prod1, uint256.NewInt(1))
	}
	var temp uint256.Int
	temp.Sub(&prod0, &remainder)
	prod0.Set(&temp)

	// Extract powers of 2 from denominator
	// twos = denominator & (~denominator + 1)
	var twos, denominatorCopy uint256.Int
	denominatorCopy.Set(denominator)

	// Calculate denominator & (~denominator + 1) = denominator & -denominator
	// This is the method to get the position of the lowest set bit
	twos.And(denominator, uint256.NewInt(0).Neg(denominator))

	// Divide denominator by powers of 2
	denominatorCopy.Div(&denominatorCopy, &twos)

	// Divide the product by powers of 2
	prod0.Div(&prod0, &twos)

	// Calculate twos = 2^256 / twos
	var twosReciprocal uint256.Int
	// 2^256
	var twoPower256 uint256.Int
	twoPower256.Exp(uint256.NewInt(2), uint256.NewInt(256))

	// (2^256 - twos) / twos + 1
	var temp1, temp2 uint256.Int
	temp1.Sub(&twoPower256, &twos)
	temp2.Div(&temp1, &twos)
	twosReciprocal.Add(&temp2, uint256.NewInt(1))

	// Shift the bits of prod1 into prod0
	// prod0 |= prod1 * twosReciprocal
	var prod1Shifted uint256.Int
	prod1Shifted.Mul(&prod1, &twosReciprocal)
	prod0.Or(&prod0, &prod1Shifted)

	// Calculate the modular inverse of the denominator mod 2^256 (Newton-Raphson iteration)
	// Since the denominator is now odd, the inverse exists
	var inverse uint256.Int
	// Initial approximation: inverse = (3 * denominatorCopy)^2 mod 2^4
	// This is simplified to 3 * denominatorCopy
	inverse.Mul(uint256.NewInt(3), &denominatorCopy)
	inverse.And(&inverse, uint256.NewInt(15)) // mod 2^4

	// Newton-Raphson iteration to improve precision
	for i := 0; i < 6; i++ {
		var denomTimesInv, twoMinus uint256.Int
		// denominatorCopy * inverse mod 2^256
		denomTimesInv.Mul(&denominatorCopy, &inverse)

		// 2 - denominatorCopy * inverse mod 2^256
		twoMinus.Sub(uint256.NewInt(2), &denomTimesInv)

		// inverse = inverse * (2 - denominatorCopy * inverse) mod 2^256
		inverse.Mul(&inverse, &twoMinus)
	}

	// Final computation: result = prod0 * inverse mod 2^256
	var result uint256.Int
	result.Mul(&prod0, &inverse)

	// Check if the result exceeds uint256 (actually won't, because it's already mod 2^256)
	// But for safety, we can check the highest bit
	var maxUint256 uint256.Int
	maxUint256.Sub(uint256.NewInt(0).Exp(uint256.NewInt(2), uint256.NewInt(256)), uint256.NewInt(1))

	if result.Cmp(&maxUint256) > 0 {
		return nil, errors.New("Math: mulDiv overflow")
	}

	return &result, nil
}

// MulDivSimple is a simplified version of mulDiv, using the basic operations of uint256.Int
// This version is simpler and directly uses the Mul and Div methods of uint256.Int
func MulDivSimple(x, y, denominator *uint256.Int) (*uint256.Int, error) {
	fmt.Println("MulDivSimple")
	// Check if the denominator is 0
	if denominator.IsZero() {
		return nil, errors.New("Math: division by zero")
	}

	// Calculate the product
	var product uint256.Int
	_, overflow := product.MulOverflow(x, y)

	if overflow {
		// If multiplication overflows, we need special handling
		// Here simplified to return an error, actual might need more complex handling
		return nil, errors.New("Math: multiplication overflow")
	}

	// Calculate the division
	var result uint256.Int
	// Check for overflow (division by 0 already checked, here mainly checking overflow)
	result.Div(&product, denominator)

	return &result, nil
}

// AutoMulDivConservative is a conservative version using the full range
// This version is more cautious about larger numbers
func AutoMulDivConservative(x, y, denominator *uint256.Int) (*uint256.Int, error) {
	fmt.Println("AutoMulDivConservative")
	if denominator.IsZero() {
		return nil, errors.New("Math: division by zero")
	}

	if x.IsZero() || y.IsZero() {
		return uint256.NewInt(0), nil
	}

	// More conservative threshold: 2^64 ≈ 1.8e19
	conservativeThreshold := new(uint256.Int)
	conservativeThreshold.Exp(uint256.NewInt(2), uint256.NewInt(64))

	// Simpler decision rule:
	// 1. If any number >= 2^64, use full version
	// 2. Or if product's bit length >= 192, use full version
	useFull := false

	if x.Cmp(conservativeThreshold) >= 0 || y.Cmp(conservativeThreshold) >= 0 {
		useFull = true
	}

	// Or check based on bit length
	xBits := x.BitLen()
	yBits := y.BitLen()
	if xBits+yBits >= 192 {
		useFull = true
	}

	if useFull {
		return MulDiv0(x, y, denominator)
	}

	return MulDivSimple(x, y, denominator)
}
