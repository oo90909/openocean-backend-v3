package mantis

import (
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/mantis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type MantisProtocol struct {
	protocol.BaseStatefulProtocol[mantisState]

	assets      []token.Token
	lpTokens    []token.Token
	feeds       []common.Address
	aggregators []common.Address
	Abi         *abi.ABI
}

func (p *MantisProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &mantisState{
		SwapAllowed: raws[0].(bool),
		BaseFee:     raws[1].(*big.Int),
		SlippageA:   raws[2].(*big.Int),
		SlippageK:   raws[3].(*big.Int),
		SlippageN:   raws[4].(*big.Int),
		LpRatio:     raws[5].(*big.Int),
	}
	for i, token := range p.lpTokens {
		state.LpState = append(state.LpState, &lpState{
			Address:            token.Address(),
			Decimals:           token.Decimals(),
			Aggregator:         p.aggregators[i],
			Asset:              raws[6+i*5].(*big.Int),
			Liability:          raws[7+i*5].(*big.Int),
			RiskProfile:        raws[8+i*5].(*big.Int),
			Price:              raws[9+i*5].(*big.Int),
			AggregatorDecimals: raws[10+i*5].(uint8),
		})
	}
	return state
}

func (p *MantisProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("swapAllowed"),
		mc.Call("baseFee"),
		mc.Call("slippageA"),
		mc.Call("slippageK"),
		mc.Call("slippageN"),
		mc.Call("lpRatio"),
	}
	for i, token := range p.lpTokens {
		lp := multicall.NewContract(token.Address(), abis.Get(mantis.MantisLPABI))
		feed := multicall.NewContract(p.feeds[i], abis.Get(mantis.MantisAggregatorABI))
		calls = append(calls,
			lp.Call("asset"),
			lp.Call("liability"),
			mc.Call("riskProfile", token.Address()),
			feed.Call("latestAnswer"),
			feed.Call("decimals"),
		)
	}
	return calls
}

func (p *MantisProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.assets, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *MantisProtocol) findLpToken(t token.Token) token.Token {
	return p.lpTokens[slices.IndexFunc(p.assets, func(v token.Token) bool { return v.Equals(t) })]
}

func (p *MantisProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || !state.SwapAllowed {
		return nil
	}
	fromLp := p.findLpToken(from)
	toLp := p.findLpToken(to)
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(fromLp, toLp, input), gas, nil
	}
}

func (p *MantisProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	data, _ := p.Abi.Pack("swap", from.Address(), to.Address(), receiver, amount, big.NewInt(0), big.NewInt(4294967295))

	var call openocean.IOpenOceanCallerCallDescription
	call = b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*3)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *MantisProtocol) processLog(s *mantisState, log *types.Log, header *types.Header) (*mantisState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["BaseFeeUpdated"].ID:
		event := new(mantis.MantisPoolBaseFeeUpdated)
		if err := state.Unpack(event, "BaseFeeUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBaseFeeUpdated(event)
	case p.Abi.Events["LPRatioUpdated"].ID:
		event := new(mantis.MantisPoolLPRatioUpdated)
		if err := state.Unpack(event, "LPRatioUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onLPRatioUpdated(event)
	case p.Abi.Events["RiskUpdated"].ID:
		event := new(mantis.MantisPoolRiskUpdated)
		if err := state.Unpack(event, "RiskUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRiskUpdated(event)
	case abis.Get(mantis.MantisLPABI).Events["AssetUpdated"].ID:
		event := new(mantis.MantisLPAssetUpdated)
		if err := state.Unpack(event, "AssetUpdated", abis.Get(mantis.MantisLPABI), log); err != nil {
			return nil, err
		}
		return s.onAssetUpdated(log.Address, event)
	case abis.Get(mantis.MantisLPABI).Events["LiabilityUpdated"].ID:
		event := new(mantis.MantisLPLiabilityUpdated)
		if err := state.Unpack(event, "LiabilityUpdated", abis.Get(mantis.MantisLPABI), log); err != nil {
			return nil, err
		}
		return s.onLiabilityUpdated(log.Address, event)
	case abis.Get(mantis.MantisAggregatorABI).Events["AnswerUpdated"].ID:
		event := new(mantis.MantisAggregatorAnswerUpdated)
		if err := state.Unpack(event, "AnswerUpdated", abis.Get(mantis.MantisAggregatorABI), log); err != nil {
			return nil, err
		}
		return s.onAnswerUpdated(log.Address, event)
	default:
		return nil, nil
	}
}
