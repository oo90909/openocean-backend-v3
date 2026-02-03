package uniswap

import (
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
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
)

type someRouterPath struct {
	routerPath
	feeIds [][32]byte
}

var someRouterAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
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
                "internalType": "address[]",
                "name": "path",
                "type": "address[]"
            },
            {
                "internalType": "bytes32[]",
                "name": "feeIds",
                "type": "bytes32[]"
            },
            {
                "internalType": "address",
                "name": "to",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "deadline",
                "type": "uint256"
            }
        ],
        "name": "swapExactTokensForTokens",
        "outputs": [
            {
                "internalType": "uint256[]",
                "name": "amounts",
                "type": "uint256[]"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

type someProtocol struct {
	protocol.BaseStatefulProtocol[someState]

	token0 token.Token
	token1 token.Token
	router common.Address
}

func (p *someProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	state := &someState{
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Balance0: raws[1].(*big.Int),
		Balance1: raws[2].(*big.Int),

		decimal0: p.token0.Decimals(),
		decimal1: p.token1.Decimals(),
	}
	fee := raws[3].([]any)
	abi.ConvertType(fee[0], &state.BaseFee)
	abi.ConvertType(fee[1], &state.DynamicFee)
	feeId := raws[4].([32]byte)
	state.FeeId = common.BytesToHash(feeId[:]).Hex()
	return state
}

func (p *someProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	fee := multicall.NewContract(p.Address(), FeePoolAbi)
	calls := []*multicall.ContractCall{mc.Call("getReserves")}
	calls = append(calls,
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		fee.Call("fee0"),
		fee.Call("feeId"),
	)
	return calls
}

func (p *someProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *someProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Sign() <= 0 || state.Reserve1.Sign() <= 0 {
		return nil
	}

	inReserve, outReserve := state.Reserve0, state.Reserve1
	targetBalance := state.Balance1
	if from.Equals(p.token1) {
		inReserve, outReserve = outReserve, inReserve
		targetBalance = state.Balance0
	}
	if targetBalance != nil && targetBalance.Sign() <= 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 300_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if new(big.Int).Add(inReserve, input).Cmp(constants.MaxUint112) > 0 {
			return constants.BigZero, gas, nil
		}
		output := state.compute(from.SortsBefore(to), input)
		if targetBalance != nil && output.Cmp(targetBalance) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *someProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *someRouterPath
	s := p.StaleState()
	if v, ok := args.PrevValues()["somePath"]; ok {
		path = v.(*someRouterPath)
		path.path = append(path.path, from.Address())
		path.feeIds = append(path.feeIds, common.HexToHash(s.FeeId))
	} else {
		path = &someRouterPath{
			routerPath: routerPath{
				from:         from,
				amount:       amount,
				distribution: b.Distribution(),
				path:         []common.Address{from.Address()},
				firstInRoute: b.FirstInRoute,
			},
			feeIds: [][32]byte{common.HexToHash(s.FeeId)},
		}
	}
	if len(args.Siblings) == 0 && len(args.Next) == 1 {
		if virtu, ok := args.Next[0].(*someProtocol); ok && virtu.router == p.router {
			args.Values()["somePath"] = path
			return
		}
	}
	path.path = append(path.path, to.Address())

	receiver := p.Receiver(b, args)
	data, _ := someRouterAbi.Pack("swapExactTokensForTokens", path.amount, constants.BigZero, path.path, path.feeIds, receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.router)
	bias := big.NewInt(4 + 32)
	approve, approveBias := b.SafeApproveCall(path.from, p.router, path.amount)
	if path.firstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCallWith(path.from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias}, path.distribution)
	}
}

func (p *someProtocol) processLog(s *someState, log *types.Log, header *types.Header) (*someState, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(uniswap.UniswapV2PoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		return &someState{
			Reserve0:   sync.Reserve0,
			Reserve1:   sync.Reserve1,
			Balance0:   sync.Reserve0,
			Balance1:   sync.Reserve1,
			BaseFee:    s.BaseFee,
			DynamicFee: s.DynamicFee,
			FeeId:      s.FeeId,
			decimal0:   p.token0.Decimals(),
			decimal1:   p.token1.Decimals(),
		}, nil
	}

	return nil, nil
}
