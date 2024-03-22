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
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
)

type OvernightProtocol struct {
	protocol.BaseStatefulProtocol[overnightState]

	usdc token.Token
	usd  token.Token
	Abi  *abi.ABI
}

func (p *OvernightProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &overnightState{
		Paused:               raws[0].(bool),
		BuyFee:               raws[1].(*big.Int),
		RedeemFee:            raws[2].(*big.Int),
		BuyFeeDenominator:    raws[3].(*big.Int),
		RedeemFeeDenominator: raws[4].(*big.Int),
		UsdcDecimals:         p.usdc.Decimals(),
		UsdDecimals:          p.usd.Decimals(),
	}
	return state
}

func (p *OvernightProtocol) Calls() []*multicall.ContractCall {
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

func (p *OvernightProtocol) Supports(t token.Token) bool {
	return p.usdc.Equals(t) || p.usd.Equals(t)
}

func (p *OvernightProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	toMint := p.toMint(from)
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(input, toMint), gas, nil
	}
}

func (p *OvernightProtocol) toMint(from token.Token) bool {
	return p.usdc.Equals(from)
}

func (p *OvernightProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	asset := p.usdc.Address()
	var data []byte
	if p.toMint(from) {
		data, _ = p.Abi.Pack("mint", overnight.ExchangeMintParams{asset, amount, ""})
	} else {
		data, _ = p.Abi.Pack("redeem", asset, amount)
	}

	var call openocean.IOpenOceanCallerCallDescription
	call = b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *OvernightProtocol) processLog(s *overnightState, log *types.Log, header *types.Header) (*overnightState, error) {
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

func (p *OvernightProtocol) Underlying() token.Token {
	return p.usdc
}

func (p *OvernightProtocol) Wrapper() token.Token {
	return p.usd
}
