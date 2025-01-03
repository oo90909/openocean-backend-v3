package usdx

import (
	"math/big"
	"slices"
	"sync/atomic"
	"time"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/usdx"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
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

type usdxProtocol struct {
	protocol.BaseStatefulProtocol[usdxState]

	sales common.Address

	initialized atomic.Bool
	bases       *cache.LoadableSimpleCache[protocol.Protocol, []token.Token]
}

var (
	ONE             = constants.BigPows[18]
	FEE_RATE_FACTOR = constants.BigPows[6]
)

type usdxState struct {
	Paused    bool           `json:"p"`
	Custodian common.Address `json:"c"`
	FeeRate   *big.Int       `json:"fee"`
}

func (p *usdxProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	custodians := raws[1].([]common.Address)
	state := &usdxState{
		Paused:    raws[0].(bool),
		Custodian: custodians[0],
		FeeRate:   raws[2].(*big.Int),
	}
	return state
}

func (p *usdxProtocol) Calls() []*multicall.ContractCall {
	pool := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		pool.Call("paused"),
		pool.Call("listCustodians"),
		pool.Call("feeRate"),
	}
}

func (p *usdxProtocol) Supports(t token.Token) bool {
	bases, _ := p.bases.Get(p)
	return slices.IndexFunc(bases, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *usdxProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 100_000)
	decimals := from.Decimals()
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		fee := constants.BigZero
		if state.FeeRate.Cmp(constants.BigZero) > 0 {
			fee = new(big.Int).Div(new(big.Int).Mul(input, state.FeeRate), FEE_RATE_FACTOR)
		}
		d := new(big.Int).Div(ONE, constants.BigPows[decimals])
		output = d.Mul(output.Sub(output, fee), d)
		return output, gas, nil
	}
}

func (p *usdxProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	state := p.StaleState()
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("buy", from.Address(), amount, state.Custodian)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *usdxProtocol) initialize() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				p.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				p.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				p.initialize()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				p.initialize()
			}()
		}
	}()

	p.Logger.Info().Msg("initialize pool")
	m := multicall.MulticallOfChain(p.ChainId())
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("listSupportedAssets"),
	}

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(p.ChainId())

	bases := make([]token.Token, 0)
	for _, raw := range raws[0].([]common.Address) {
		base, err := tl.Locate(raw)
		if err != nil {
			return err
		}
		bases = append(bases, base)
	}
	if p.bases == nil {
		p.bases = cache.NewLoadableSimpleCache[protocol.Protocol, []token.Token](nil)
	}
	p.bases.Reload(p, func(key protocol.Protocol, current []token.Token) ([]token.Token, error) {
		if len(current) == 0 {
			current = make([]token.Token, 0, len(bases))
		}
		for _, base := range bases {
			if slices.IndexFunc(current, func(t token.Token) bool { return t.Equals(base) }) < 0 {
				current = append(current, base)
			}
		}
		return current, nil
	})

	p.initialized.Store(true)
	return
}

func (p *usdxProtocol) processLog(s *usdxState, log *types.Log, header *types.Header) (*usdxState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Paused"].ID:
		return &usdxState{Paused: true, Custodian: s.Custodian, FeeRate: s.FeeRate}, nil
	case p.Abi.Events["Unpaused"].ID:
		return &usdxState{Paused: false, Custodian: s.Custodian, FeeRate: s.FeeRate}, nil
	case p.Abi.Events["UpdateFeeRate"].ID:
		event := new(usdx.UsdxSalesUpdateFeeRate)
		if err := state.Unpack(event, "UpdateFeeRate", p.Abi, log); err != nil {
			return nil, err
		}
		return &usdxState{Paused: s.Paused, Custodian: s.Custodian, FeeRate: event.NewFeeRate}, nil
	case p.Abi.Events["CustodianAddressRemoved"].ID:
		custodian := new(usdx.UsdxSalesCustodianAddressRemoved)
		if err := state.Unpack(custodian, "CustodianAddressRemoved", p.Abi, log); err != nil {
			return nil, err
		}
		p := s.Paused
		if custodian.Custodian == s.Custodian {
			p = true
		}
		return &usdxState{Paused: p, Custodian: s.Custodian, FeeRate: s.FeeRate}, nil
	default:
		return nil, nil
	}
}
