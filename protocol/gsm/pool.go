package gsm

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/gsm"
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
	Capacity     *big.Int `json:"cap"`
	Available    *big.Int `json:"avl"`
	GhoBalance   *big.Int `json:"gb"`
	AssetBalance *big.Int `json:"ab"`
}

func (s *gsmState) buy(asset token.Token, amount *big.Int) *big.Int {
	if amount.Cmp(s.Available) > 0 {
		return constants.BigZero
	}
	amount = math.MulDivRoundingDown(amount, maxFee, new(big.Int).Add(maxFee, buyFee))
	output := math.MulDivRoundingDown(amount, constants.BigPows[asset.Decimals()], priceRatio)
	if output.Cmp(s.AssetBalance) > 0 {
		return constants.BigZero
	}
	return output
}

func (s *gsmState) sell(asset token.Token, amount *big.Int) *big.Int {
	if new(big.Int).Add(s.Available, amount).Cmp(s.Capacity) > 0 {
		return constants.BigZero
	}
	output := math.MulDivRoundingDown(amount, priceRatio, constants.BigPows[asset.Decimals()])
	if output.Cmp(s.GhoBalance) > 0 {
		return constants.BigZero
	}
	return output
}

type gsmProtocol struct {
	protocol.BaseStatefulProtocol[gsmState]

	gho   token.Token
	asset token.Token
}

func (p *gsmProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &gsmState{
		Capacity:     raws[0].(*big.Int),
		Available:    raws[1].(*big.Int),
		GhoBalance:   raws[2].(*big.Int),
		AssetBalance: raws[3].(*big.Int),
	}
}

func (p *gsmProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getExposureCap"),
		mc.Call("getAvailableLiquidity"),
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
	var gas *big.Int
	if from.Equals(p.gho) {
		gas = big.NewInt(130_000)
	} else {
		gas = big.NewInt(100_000)
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.gho) {
			output = state.buy(p.asset, input)
		} else {
			output = state.sell(p.asset, input)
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
					Capacity:     s.Capacity,
					Available:    s.Available,
					GhoBalance:   new(big.Int).Sub(s.GhoBalance, transfer.Value),
					AssetBalance: s.AssetBalance,
				}, nil
			} else if to == p.Address() {
				return &gsmState{
					Capacity:     s.Capacity,
					Available:    s.Available,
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
					Capacity:     s.Capacity,
					Available:    s.Available,
					GhoBalance:   s.GhoBalance,
					AssetBalance: new(big.Int).Sub(s.AssetBalance, transfer.Value),
				}, nil
			} else if to == p.Address() {
				return &gsmState{
					Capacity:     s.Capacity,
					Available:    s.Available,
					GhoBalance:   s.GhoBalance,
					AssetBalance: new(big.Int).Add(s.AssetBalance, transfer.Value),
				}, nil
			}
		}
		return nil, nil
	}

	switch log.Topics[0] {
	case p.Abi.Events["BuyAsset"].ID:
		event := new(gsm.GsmBuyAsset)
		if err := state.Unpack(event, "BuyAsset", p.Abi, log); err != nil {
			return nil, err
		}
		return &gsmState{
			Capacity:     s.Capacity,
			Available:    new(big.Int).Sub(s.Available, event.UnderlyingAmount),
			GhoBalance:   s.GhoBalance,
			AssetBalance: s.AssetBalance,
		}, nil
	case p.Abi.Events["SellAsset"].ID:
		event := new(gsm.GsmSellAsset)
		if err := state.Unpack(event, "SellAsset", p.Abi, log); err != nil {
			return nil, err
		}
		return &gsmState{
			Capacity:     s.Capacity,
			Available:    new(big.Int).Add(s.Available, event.UnderlyingAmount),
			GhoBalance:   s.GhoBalance,
			AssetBalance: s.AssetBalance,
		}, nil
	case p.Abi.Events["ExposureCapUpdated"].ID:
		event := new(gsm.GsmExposureCapUpdated)
		if err := state.Unpack(event, "ExposureCapUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &gsmState{
			Capacity:     event.NewExposureCap,
			Available:    s.Available,
			GhoBalance:   s.GhoBalance,
			AssetBalance: s.AssetBalance,
		}, nil
	default:
		return nil, nil
	}
}
