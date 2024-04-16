package mantis

import (
	"math/big"
	"slices"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/mantis"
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
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var mantisLpAbi = abis.Get(mantis.MantisLPABI)

type mantisAsset struct {
	asset      token.Token
	lp         common.Address
	feed       common.Address
	aggregator common.Address
}

type mantisProtocol struct {
	protocol.BaseStatefulProtocol[mantisState]

	assets      []*mantisAsset
	initialized atomic.Bool
}

func (p *mantisProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &mantisState{
		SwapAllowed: raws[0].(bool),
		BaseFee:     raws[1].(*big.Int),
		SlippageA:   raws[2].(*big.Int),
		SlippageK:   raws[3].(*big.Int),
		SlippageN:   raws[4].(*big.Int),
		LpRatio:     raws[5].(*big.Int),
	}
	for i := range p.assets {
		asset := &assetState{
			Decimals:           raws[6+i*6].(uint8),
			Asset:              raws[7+i*6].(*big.Int),
			Liability:          raws[8+i*6].(*big.Int),
			RiskProfile:        raws[9+i*6].(*big.Int),
			AggregatorDecimals: raws[11+i*6].(uint8),
		}
		asset.setPrice(raws[10+i*6].(*big.Int))
		state.Assets = append(state.Assets, asset)
	}
	return state
}

func (p *mantisProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("swapAllowed"),
		mc.Call("baseFee"),
		mc.Call("slippageA"),
		mc.Call("slippageK"),
		mc.Call("slippageN"),
		mc.Call("lpRatio"),
	}
	for _, asset := range p.assets {
		lp := multicall.NewContract(asset.lp, mantisLpAbi)
		feed := multicall.NewContract(asset.feed, &abis.ChainlinkAbi)
		calls = append(calls,
			lp.Call("decimals"),
			lp.Call("asset"),
			lp.Call("liability"),
			mc.Call("riskProfile", asset.lp),
			feed.Call("latestAnswer"),
			feed.Call("decimals"),
		)
	}
	return calls
}

func (p *mantisProtocol) Supports(t token.Token) bool {
	return slices.ContainsFunc(p.assets, func(v *mantisAsset) bool { return v.asset.Equals(t) })
}

func (p *mantisProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || !state.SwapAllowed {
		return nil
	}
	i := slices.IndexFunc(p.assets, func(a *mantisAsset) bool { return a.asset.Equals(from) })
	j := slices.IndexFunc(p.assets, func(a *mantisAsset) bool { return a.asset.Equals(to) })
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, input), gas, nil
	}
}

func (p *mantisProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	data, _ := p.Abi.Pack("swap", from.Address(), to.Address(), receiver, amount, big.NewInt(0), constants.Deadline)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*3)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *mantisProtocol) initialize() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				p.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				p.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second)
				p.initialize()
			}()
		}
	}()

	m := multicall.MulticallOfChain(p.ChainId())
	pool := multicall.NewContract(p.Address(), p.Abi)
	calls := make([]*multicall.ContractCall, len(p.assets))
	for i, a := range p.assets {
		calls[i] = pool.Call("tokenLPs", a.asset.Address())
	}

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	lps := make([]common.Address, len(p.assets))
	for i, a := range p.assets {
		a.lp = raws[i].(common.Address)
		lps[i] = a.lp
		calls[i] = pool.Call("priceFeeds", a.lp)
	}

	ctx, cancel = config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	for i, a := range p.assets {
		a.feed = raws[i].(common.Address)
		calls[i] = multicall.NewContract(a.feed, &abis.ChainlinkAbi).Call("aggregator")
	}

	ctx, cancel = config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	aggregators := make([]common.Address, len(p.assets))
	for i, a := range p.assets {
		a.aggregator = raws[i].(common.Address)
		aggregators[i] = a.aggregator
	}
	p.LogSubscriberConfig.Collaterals = append(aggregators, lps...)
	p.initialized.Store(true)

	return
}

func (p *mantisProtocol) processLog(s *mantisState, log *types.Log, header *types.Header) (*mantisState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["BaseFeeUpdated"].ID:
		event := new(mantis.MantisPoolBaseFeeUpdated)
		if err := state.Unpack(event, "BaseFeeUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.BaseFee = event.BaseFee
		return c, nil
	case p.Abi.Events["LPRatioUpdated"].ID:
		event := new(mantis.MantisPoolLPRatioUpdated)
		if err := state.Unpack(event, "LPRatioUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.LpRatio = event.LpRatio
		return c, nil
	case p.Abi.Events["RiskUpdated"].ID:
		event := new(mantis.MantisPoolRiskUpdated)
		if err := state.Unpack(event, "RiskUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(p.assets, func(a *mantisAsset) bool { return a.asset.Address() == event.Token }); i >= 0 {
			c := s.clone()
			c.Assets[i].RiskProfile = event.Risk
			return c, nil
		}
		return nil, nil
	case mantisLpAbi.Events["AssetUpdated"].ID:
		event := new(mantis.MantisLPAssetUpdated)
		if err := state.Unpack(event, "AssetUpdated", mantisLpAbi, log); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(p.assets, func(a *mantisAsset) bool { return a.lp == log.Address }); i >= 0 {
			c := s.clone()
			c.Assets[i].Asset = event.NewAmount
			return c, nil
		}
		return nil, nil
	case mantisLpAbi.Events["LiabilityUpdated"].ID:
		event := new(mantis.MantisLPLiabilityUpdated)
		if err := state.Unpack(event, "LiabilityUpdated", mantisLpAbi, log); err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(p.assets, func(a *mantisAsset) bool { return a.lp == log.Address }); i >= 0 {
			c := s.clone()
			c.Assets[i].Liability = event.NewAmount
			return c, nil
		}
		return nil, nil
	case constants.ChainlinkAnswerUpdatedEventId:
		if i := slices.IndexFunc(p.LogSubscriberConfig.Collaterals, func(a common.Address) bool { return a == log.Address }); i >= 0 {
			c := s.clone()
			price := log.Topics[1].Big()
			c.Assets[i].setPrice(price)
			return c, nil
		}
		return nil, nil
	default:
		return nil, nil
	}
}
