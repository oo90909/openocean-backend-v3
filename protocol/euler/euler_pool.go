package euler

import (
	"math/big"
	"strings"
	"sync/atomic"
	"time"

	"backend.v3/abis/generated/euler"
	"backend.v3/abis/generated/openocean"
	"backend.v3/config"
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
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var peripheryAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "eulerSwap",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "tokenIn",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "tokenOut",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "amountIn",
                "type": "uint256"
            },
            {
                "internalType": "address",
                "name": "receiver",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "amountOutMin",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "deadline",
                "type": "uint256"
            }
        ],
        "name": "swapExactIn",
        "outputs": [],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

var evcAbi, _ = abi.JSON(strings.NewReader(`[
	{
        "inputs": [
            {
                "internalType": "address",
                "name": "account",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "operator",
                "type": "address"
            }
        ],
        "name": "isAccountOperatorAuthorized",
        "outputs": [
            {
                "internalType": "bool",
                "name": "",
                "type": "bool"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var vaultAbi, _ = abi.JSON(strings.NewReader(`[
	{
        "inputs": [
            {
                "internalType": "address",
                "name": "account",
                "type": "address"
            }
        ],
        "name": "debtOf",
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
                "name": "account",
                "type": "address"
            }
        ],
        "name": "maxDeposit",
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
        "name": "caps",
        "outputs": [
            {
                "internalType": "uint16",
                "name": "supplyCap",
                "type": "uint16"
            },
            {
                "internalType": "uint16",
                "name": "borrowCap",
                "type": "uint16"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "totalBorrows",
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
                "name": "account",
                "type": "address"
            }
        ],
        "name": "balanceOf",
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
        "name": "cash",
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
    }
]`))

type eulerSwapProtocol struct {
	protocol.BaseStatefulProtocol[eulerSwapState]

	initialized  atomic.Bool
	evc          common.Address
	vault0       common.Address
	vault1       common.Address
	eulerAccount common.Address

	token0 token.Token
	token1 token.Token
}

func (p *eulerSwapProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	var params euler.IEulerSwapParams
	abi.ConvertType(raws[1], &params)
	reserves := raws[2].([]any)
	n := 8

	state := &eulerSwapState{
		Auth:                raws[0].(bool),
		EquilibriumReserve0: params.EquilibriumReserve0,
		EquilibriumReserve1: params.EquilibriumReserve1,
		PriceX:              params.PriceX,
		PriceY:              params.PriceY,
		ConcentrationX:      params.ConcentrationX,
		ConcentrationY:      params.ConcentrationY,
		Fee:                 params.Fee,
		Reserve0:            reserves[0].(*big.Int),
		Reserve1:            reserves[1].(*big.Int),
		Vault0: &vaultState{
			DebtOf:       raws[3].(*big.Int),
			MaxDeposit:   raws[4].(*big.Int),
			BalanceOf:    raws[5].(*big.Int),
			Cash:         raws[6].(*big.Int),
			BorrowCap:    new(big.Int).SetUint64(uint64(raws[7].([]any)[1].(uint16))),
			TotalBorrows: raws[8].(*big.Int),
			TotalAssets:  raws[9].(*big.Int),
			TotalSupply:  raws[10].(*big.Int),
		},
		Vault1: &vaultState{
			DebtOf:       raws[3+n].(*big.Int),
			MaxDeposit:   raws[4+n].(*big.Int),
			BalanceOf:    raws[5+n].(*big.Int),
			Cash:         raws[6+n].(*big.Int),
			BorrowCap:    new(big.Int).SetUint64(uint64(raws[7+n].([]any)[1].(uint16))),
			TotalBorrows: raws[8+n].(*big.Int),
			TotalAssets:  raws[9+n].(*big.Int),
			TotalSupply:  raws[10+n].(*big.Int),
		},
	}
	return state
}

func (p *eulerSwapProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	evc := multicall.NewContract(p.evc, &evcAbi)
	vault0 := multicall.NewContract(p.vault0, &vaultAbi)
	vault1 := multicall.NewContract(p.vault1, &vaultAbi)
	calls := []*multicall.ContractCall{
		evc.Call("isAccountOperatorAuthorized", p.eulerAccount, p.Address()),
		mc.Call("getParams"),
		mc.Call("getReserves"),
		vault0.Call("debtOf", p.eulerAccount),
		vault0.Call("maxDeposit", p.eulerAccount),
		vault0.Call("balanceOf", p.eulerAccount),
		vault0.Call("cash"),
		vault0.Call("caps"),
		vault0.Call("totalBorrows"),
		vault0.Call("totalAssets"),
		vault0.Call("totalSupply"),
		vault1.Call("debtOf", p.eulerAccount),
		vault1.Call("maxDeposit", p.eulerAccount),
		vault1.Call("balanceOf", p.eulerAccount),
		vault1.Call("cash"),
		vault1.Call("caps"),
		vault1.Call("totalBorrows"),
		vault1.Call("totalAssets"),
		vault1.Call("totalSupply"),
	}
	return calls
}

func (p *eulerSwapProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *eulerSwapProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 480_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, from.SortsBefore(to)), gas, nil
	}
}

func (p *eulerSwapProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	data, _ := peripheryAbi.Pack("swapExactIn", p.Address(), from.Address(), to.Address(), amount, receiver, constants.BigZero, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.Factory().(*EulerSwapProtocolFactory).periphery)
	bias := big.NewInt(4 + 3*32)

	approve, approveBias := b.SafeApproveCall(from, p.Factory().(*EulerSwapProtocolFactory).periphery, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, b.Distribution())
	}
}

func (p *eulerSwapProtocol) processLog(s *eulerSwapState, log *types.Log, header *types.Header) (*eulerSwapState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Swap"].ID:
		swap := new(euler.EulerSwapPoolSwap)
		if err := state.Unpack(swap, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		s.Reserve0 = swap.Reserve0
		s.Reserve1 = swap.Reserve1
		return s, nil
	default:
		return nil, nil
	}
}

func (p *eulerSwapProtocol) initialize() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				p.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				p.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				p.initialize()
			}()
		}
	}()

	p.Logger.Info().Msg("initialize pool address")
	m := multicall.MulticallOfChain(p.ChainId())
	pool := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		pool.Call("EVC"),
		pool.Call("getParams"),
	}

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	p.evc = raws[0].(common.Address)

	var params euler.IEulerSwapParams
	abi.ConvertType(raws[1], &params)
	p.vault0 = params.Vault0
	p.vault1 = params.Vault1
	p.eulerAccount = params.EulerAccount

	p.initialized.Store(true)
	return
}
