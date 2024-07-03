package syncswap

import (
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/syncswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var vaultAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
          {
            "internalType": "address",
            "name": "token",
            "type": "address"
          },
          {
            "internalType": "address",
            "name": "to",
            "type": "address"
          },
          {
            "internalType": "uint256",
            "name": "amount",
            "type": "uint256"
          }
        ],
        "name": "transferAndDeposit",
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
]`))

type syncSwapProtocol struct {
	protocol.BaseStatefulProtocol[syncSwapState]

	token0 token.Token
	token1 token.Token
	vault  common.Address
	stable bool
}

func (p *syncSwapProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	state := &syncSwapState{
		Reserve0: reserves[0].(*big.Int),
		Reserve1: reserves[1].(*big.Int),
		Fees:     []*big.Int{raws[1].(*big.Int), raws[2].(*big.Int)},
	}
	return state
}

func (p *syncSwapProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getReserves"),
		mc.Call("getSwapFee", constants.ZeroAddress, p.token0.Address(), p.token1.Address(), []byte{}),
		mc.Call("getSwapFee", constants.ZeroAddress, p.token1.Address(), p.token0.Address(), []byte{}),
	}
}

func (p *syncSwapProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *syncSwapProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if state.Reserve0.Cmp(constants.BigZero) <= 0 || state.Reserve1.Cmp(constants.BigZero) <= 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, p.stable, input), gas, nil
	}
}

func (p *syncSwapProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	var withdrawMode uint8 = 2
	allSyncSwap := args.EverySiblings(func(p protocol.Protocol) bool {
		_, ok := p.(*syncSwapProtocol)
		return ok
	})
	if allSyncSwap && len(args.Next) == 1 {
		if _, ok := args.Next[0].(*syncSwapProtocol); ok {
			receiver = args.Next[0].Address()
			withdrawMode = 0
		}
	}

	input := from.Address()
	if from.Native() {
		input = constants.ZeroAddress
	}
	arguments := abi.Arguments{
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.AddressType},
		abi.Argument{Type: abis.Uint8Type},
	}
	calldata, _ := arguments.Pack(input, receiver, withdrawMode)
	call, _ := p.Abi.Pack("swap", calldata, b.Request.Caller, constants.ZeroAddress, []byte{})
	swap := b.BuildCallWithTarget(call, p.Address())

	singleRoute, _ := b.SingleAndDirectRoute()
	if singleRoute && len(args.Prev) > 0 && slices.Every(args.Prev, func(_ int, p protocol.Protocol) bool {
		_, ok := p.(*syncSwapProtocol)
		return ok
	}) {
		// balance already synchronized
		b.Append(swap)
	} else {
		amount := constants.BigOne
		if b.FirstInRoute {
			amount = b.EffectiveInput()
		}

		call, _ = vaultAbi.Pack("transferAndDeposit", input, p.Address(), amount)
		deposit := b.BuildCallWithTarget(call, p.vault)
		depositBias := big.NewInt(4 + 32*2)
		approve, approveBias := b.SafeApproveCall(from, p.vault, amount)

		if b.FirstInRoute {
			b.Append(approve, deposit, swap)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, deposit}, []*big.Int{approveBias, depositBias}).Append(swap)
		}
	}
}

func (p *syncSwapProtocol) Identifier() string {
	return p.Factory().(*SyncSwapProtocolFactory).identifier(p.token0, p.token1)
}

func (p *syncSwapProtocol) processLog(s *syncSwapState, log *types.Log, header *types.Header) (*syncSwapState, error) {
	if log.Topics[0] == p.Abi.Events["Sync"].ID {
		sync := new(syncswap.SyncSwapPoolSync)
		if err := state.Unpack(sync, "Sync", p.Abi, log); err != nil {
			return nil, err
		}
		result := &syncSwapState{Reserve0: sync.Reserve0, Reserve1: sync.Reserve1}
		if s != nil {
			result.Fees = s.Fees
		}
		return result, nil
	}
	return nil, nil
}
