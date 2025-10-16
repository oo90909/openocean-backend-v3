package kuru

import (
	"encoding/hex"
	"math/big"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
)

type kuruProtocol struct {
	protocol.BaseStatefulProtocol[kuruState]

	router common.Address
	base   token.Token
	quote  token.Token
}

func (p *kuruProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *kuruProtocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &kuruState{Invalid: true}
	}
	raws := raw.([]any)
	mp := raws[0].([]any)
	vp := raws[1].([]any)
	state := &kuruState{
		MarketParams: &marketParams{
			PricePrecision: big.NewInt(int64(mp[0].(uint32))),
			SizePrecision:  mp[1].(*big.Int),
			MinSize:        mp[7].(*big.Int),
			MaxSize:        mp[8].(*big.Int),
			TakerFeeBps:    mp[9].(*big.Int),
		},
		VaultParams: &vaultParams{
			KuruAmmVault:           vp[0].(common.Address),
			VaultBestBid:           vp[1].(*big.Int),
			BidPartiallyFilledSize: vp[2].(*big.Int),
			VaultBestAsk:           vp[3].(*big.Int),
			AskPartiallyFilledSize: vp[4].(*big.Int),
			VaultBidOrderSize:      vp[5].(*big.Int),
			VaultAskOrderSize:      vp[6].(*big.Int),
			Spread:                 vp[7].(*big.Int),
		},
	}
	state.normalizeL2OrderBook(hex.EncodeToString(raws[2].([]byte)))
	return state
}

func (p *kuruProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getMarketParams"),
		mc.Call("getVaultParams"),
		mc.Call("getL2Book"),
	}
}

func (p *kuruProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Invalid {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 280_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		size := rfq.Normalize(input, from.Decimals())
		var output *big.Float
		if p.base.Equals(from) {
			output = state.sell(size)
		} else {
			output = state.buy(size)
		}
		return rfq.Denormalize(output, to.Decimals()), gas, nil
	}
}

func (p *kuruProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	bias := big.NewInt(4 + 5*32)
	data, _ := router.Pack("anyToAnySwap", []common.Address{p.Address()}, []bool{p.quote.Equals(from)}, []bool{from.Native()}, from.Address(), to.Address(), amount, constants.BigZero)

	if from.Native() {
		call := b.BuildCallWithTargetAndValue(data, p.router, amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		call := b.BuildCallWithTargetAndValue(data, p.router, constants.BigZero)
		approve, approveBias := b.SafeApproveCall(from, p.router, amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}
