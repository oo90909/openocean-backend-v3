package gsm

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/core/types"
)

var (
	priceRatio = constants.BigPows[18]
	maxFee     = constants.BigPows[4]
	buyFee     = big.NewInt(20)
)

type gsmState struct {
	GhoBalance   *big.Int `json:"gb"`
	AssetBalance *big.Int `json:"ab"`
}

type gsmProtocol struct {
	protocol.BaseStatefulProtocol[gsmState]

	gho   token.Token
	asset token.Token
}

func (p *gsmProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &gsmState{
		GhoBalance:   raws[0].(*big.Int),
		AssetBalance: raws[1].(*big.Int),
	}
}

func (p *gsmProtocol) Calls() []*multicall.ContractCall {
	return []*multicall.ContractCall{
		multicall.NewContract(p.gho.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.asset.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *gsmProtocol) Supports(t token.Token) bool {
	return p.gho.Equals(t) || p.asset.Equals(t)
}

func (p *gsmProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	// TODO handle dynamic buy through caller contract
	if from.Equals(p.gho) {
		if slices.Some(args.Prev, func(_ int, e protocol.Protocol) bool {
			return !e.Flags().Slipless
		}) {
			return nil
		}
	}
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	var gas, balance *big.Int
	if from.Equals(p.gho) {
		gas = big.NewInt(130_000)
		balance = state.AssetBalance
	} else {
		gas = big.NewInt(100_000)
		balance = state.GhoBalance
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.gho) {
			output = p.buy(input)
		} else {
			output = p.sell(input)
		}
		if output.Cmp(balance) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *gsmProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	var data []byte
	if from.Equals(p.gho) {
		data, _ = p.Abi.Pack("buyAsset", args.Output, receiver)
	} else {
		data, _ = p.Abi.Pack("sellAsset", amount, receiver)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *gsmProtocol) buy(amount *big.Int) *big.Int {
	amount = math.MulDivRoundingDown(amount, maxFee, new(big.Int).Add(maxFee, buyFee))
	return math.MulDivRoundingDown(amount, constants.BigPows[p.asset.Decimals()], priceRatio)
}

func (p *gsmProtocol) sell(amount *big.Int) *big.Int {
	return math.MulDivRoundingDown(amount, priceRatio, constants.BigPows[p.asset.Decimals()])
}

func (p *gsmProtocol) processLog(s *gsmState, log *types.Log, header *types.Header) (*gsmState, error) {
	if log.Address == p.gho.Address() {
		// token transfer logs
		if ok, from, to := state.UnpackTokenTransfer(log); ok {
			transfer := new(erc20.ERC20Transfer)
			if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
				return nil, err
			}
			if from == p.Address() {
				return &gsmState{
					GhoBalance:   new(big.Int).Sub(s.GhoBalance, transfer.Value),
					AssetBalance: s.AssetBalance,
				}, nil
			} else if to == p.Address() {
				return &gsmState{
					GhoBalance:   new(big.Int).Add(s.GhoBalance, transfer.Value),
					AssetBalance: s.AssetBalance,
				}, nil
			}
		}
		return nil, nil
	} else if log.Address == p.asset.Address() {
		// token transfer logs
		if ok, from, to := state.UnpackTokenTransfer(log); ok {
			transfer := new(erc20.ERC20Transfer)
			if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
				return nil, err
			}
			if from == p.Address() {
				return &gsmState{
					GhoBalance:   s.GhoBalance,
					AssetBalance: new(big.Int).Sub(s.AssetBalance, transfer.Value),
				}, nil
			} else if to == p.Address() {
				return &gsmState{
					GhoBalance:   s.GhoBalance,
					AssetBalance: new(big.Int).Add(s.AssetBalance, transfer.Value),
				}, nil
			}
		}
		return nil, nil
	}

	return nil, nil
}
