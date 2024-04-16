package overnight

import (
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/overnight"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/core/types"
)

type overnightProtocol struct {
	protocol.BaseStatefulProtocol[overnightState]

	asset  token.Token
	rebase token.Token
}

func (p *overnightProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &overnightState{
		Paused:               raws[0].(bool),
		BuyFee:               raws[1].(*big.Int),
		RedeemFee:            raws[2].(*big.Int),
		BuyFeeDenominator:    raws[3].(*big.Int),
		RedeemFeeDenominator: raws[4].(*big.Int),
		AssetDecimals:        p.asset.Decimals(),
		RebaseDecimals:       p.rebase.Decimals(),
	}
	return state
}

func (p *overnightProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("paused"),
		mc.Call("buyFee"),
		mc.Call("redeemFee"),
		mc.Call("buyFeeDenominator"),
		mc.Call("redeemFeeDenominator"),
	}
	return calls
}

func (p *overnightProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.rebase.Equals(t)
}

func (p *overnightProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 600_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, p.asset.Equals(from)), gas, nil
	}
}

func (p *overnightProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	var bias *big.Int
	if p.asset.Equals(from) {
		data, _ = p.Abi.Pack("mint", overnight.ExchangeMintParams{Asset: p.asset.Address(), Amount: amount})
		bias = big.NewInt(4 + 32*2)
	} else {
		data, _ = p.Abi.Pack("redeem", p.asset.Address(), amount)
		bias = big.NewInt(4 + 32)
	}
	call := b.BuildCallWithTarget(data, p.Address())

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *overnightProtocol) processLog(s *overnightState, log *types.Log, header *types.Header) (*overnightState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Paused"].ID:
		return s.onPaused()
	case p.Abi.Events["Unpaused"].ID:
		return s.onUnpaused()
	case p.Abi.Events["BuyFeeUpdated"].ID:
		event := new(overnight.OvernightExchangeBuyFeeUpdated)
		if err := state.Unpack(event, "BuyFeeUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBuyFeeUpdated(event)
	case p.Abi.Events["RedeemFeeUpdated"].ID:
		event := new(overnight.OvernightExchangeRedeemFeeUpdated)
		if err := state.Unpack(event, "RedeemFeeUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRedeemFeeUpdated(event)
	default:
		return nil, nil
	}
}

func (p *overnightProtocol) Underlying() token.Token {
	return p.asset
}

func (p *overnightProtocol) Wrapper() token.Token {
	return p.rebase
}
