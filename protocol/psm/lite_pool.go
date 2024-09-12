package psm

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type litePsmState struct {
	SellFee     *big.Int `json:"sf"` // tin
	BuyFee      *big.Int `json:"bf"` // tout
	DaiBalance  *big.Int `json:"db"`
	GemBalance  *big.Int `json:"gb"`
	GemDecimals uint8    `json:"dec"`
}

func (s *litePsmState) sell(input *big.Int) *big.Int {
	output := new(big.Int).Mul(input, constants.BigPows[18-s.GemDecimals])
	fee := new(big.Int).Mul(output, s.SellFee)
	output = fee.Div(fee, constants.BigPows[18]).Sub(output, fee)
	if output.Cmp(s.DaiBalance) > 0 {
		return output.SetUint64(0)
	}
	return output
}

func (s *litePsmState) buy(input *big.Int) *big.Int {
	wad := constants.BigPows[18]
	output := new(big.Int).Div(input, constants.BigPows[18-s.GemDecimals])
	output = output.Mul(output, wad).Div(output, new(big.Int).Add(wad, s.BuyFee))
	if output.Cmp(s.GemBalance) > 0 {
		return output.SetUint64(0)
	}
	return output
}

type litePsmProtocol struct {
	protocol.BaseStatefulProtocol[litePsmState]

	pocket common.Address
	dai    token.Token
	gem    token.Token
}

func (p *litePsmProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &litePsmState{
		SellFee:     raws[0].(*big.Int),
		BuyFee:      raws[1].(*big.Int),
		DaiBalance:  raws[2].(*big.Int),
		GemBalance:  raws[3].(*big.Int),
		GemDecimals: p.gem.Decimals(),
	}
}

func (p *litePsmProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("tin"),
		mc.Call("tout"),
		multicall.NewContract(p.dai.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.gem.Address(), abis.Erc20Abi).Call("balanceOf", p.pocket),
	}
}

func (p *litePsmProtocol) Supports(t token.Token) bool {
	return p.dai.Equals(t) || p.gem.Equals(t)
}

func (p *litePsmProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(80_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.gem) {
			output = state.sell(input)
		} else {
			output = state.buy(input)
		}
		return output, gas, nil
	}
}

func (p *litePsmProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	var call openocean.IOpenOceanCallerCallDescription
	if from.Equals(p.gem) {
		data, _ := p.Abi.Pack("sellGem", receiver, amount)
		call = b.BuildCallWithTarget(data, p.Address())
	} else {
		state := p.StaleState()
		data, _ := abis.CallerAbi.Pack("buyGemByDaiAmount", receiver, amount, p.Address(), big.NewInt(int64(p.gem.Decimals())), state.BuyFee)
		call = b.BuildCall(data)
	}
	bias := big.NewInt(4 + 32)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
