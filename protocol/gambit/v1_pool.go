package gambit

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/gambit"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

func (v V1Variant) calls(vault, chainlink, pf, fast *multicall.Contract, variantFastPriceFeed bool, token common.Address) []*multicall.ContractCall {
	calls := []*multicall.ContractCall{
		vault.Call("stableTokens", token),      // set by governor, no event
		vault.Call("whitelistedTokens", token), // set by governor, no event
		vault.Call(fmt.Sprintf("%sAmounts", strings.ToLower(string(v))), token),
		vault.Call(fmt.Sprintf("max%sAmounts", v), token), // set by governor, no event
		vault.Call("bufferAmounts", token),                // set by governor, no event
		vault.Call("poolAmounts", token),
		vault.Call("reservedAmounts", token),
		vault.Call("tokenWeights", token), // set by governor, no event
		chainlink.Call("latestAnswer"),
		pf.Call("strictStableTokens", token),
		pf.Call("spreadBasisPoints", token),
		pf.Call("isAdjustmentAdditive", token),
		pf.Call("adjustmentBasisPoints", token),
		pf.Call("priceDecimals", token),
		fast.Call("prices", token),
	}
	if variantFastPriceFeed {
		return append(calls, fast.Call("favorFastPrice0"))
	}
	return append(calls, fast.Call("favorFastPrice", token))
}

type gambitV1Protocol struct {
	protocol.BaseStatefulProtocol[gambitV1State]

	variant V1Variant
	tokens  []token.Token

	initialized     atomic.Bool
	gambit          common.Address
	priceFeed       common.Address
	fastPriceFeed   common.Address
	fastPriceEvents common.Address
	chainlinks      []common.Address
	chainlinkEvents []common.Address
}

func (p *gambitV1Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)

	state := new(gambitV1State)
	state.SwapEnabled = raws[0].(bool)
	state.TotalTokenWeights = raws[1].(*big.Int)
	state.GambitSupply = raws[2].(*big.Int)

	state.Fee.StableSwapFeeBasisPoints = raws[3].(*big.Int)
	state.Fee.SwapFeeBasisPoints = raws[4].(*big.Int)
	state.Fee.StableTaxBasisPoints = raws[5].(*big.Int)
	state.Fee.TaxBasisPoints = raws[6].(*big.Int)
	state.Fee.MintBurnFeeBasisPoints = raws[7].(*big.Int)
	state.Fee.HasDynamicFees = raws[8].(bool)

	state.Price.SecondaryPriceEnabled = raws[9].(bool)
	state.Price.MaxStrictPriceDeviation = raws[10].(*big.Int)
	state.Price.PriceDuration = raws[11].(*big.Int)
	state.Price.LastUpdatedAt = raws[12].(*big.Int)
	state.Price.MaxDeviationBasisPoints = raws[13].(*big.Int)

	var bias int
	if p.variantFastPriceFeed() {
		state.Price.VariantFastPriceFeed = true
		state.Price.VolBasisPoints = raws[14].(*big.Int)
		bias = 14
	} else {
		state.Price.SpreadBasisPointsIfInactive = raws[14].(*big.Int)
		state.Price.SpreadBasisPointsIfChainError = raws[15].(*big.Int)
		state.Price.MaxPriceUpdateDelay = raws[16].(*big.Int)
		bias = 16
	}

	state.Tokens = make([]*gambitV1Token, len(p.tokens))
	state.Price.Tokens = make([]*gambitV1PriceToken, len(p.tokens))
	for i := range p.tokens {
		state.Tokens[i] = &gambitV1Token{
			Stable:          raws[i*16+bias+1].(bool),
			Whitelisted:     raws[i*16+bias+2].(bool),
			Amounts:         raws[i*16+bias+3].(*big.Int),
			MaxAmounts:      raws[i*16+bias+4].(*big.Int),
			BufferAmounts:   raws[i*16+bias+5].(*big.Int),
			PoolAmounts:     raws[i*16+bias+6].(*big.Int),
			ReservedAmounts: raws[i*16+bias+7].(*big.Int),
			Weights:         raws[i*16+bias+8].(*big.Int),
		}
		state.Price.Tokens[i] = &gambitV1PriceToken{
			ChainlinkPrice:        raws[i*16+bias+9].(*big.Int),
			StrictStable:          raws[i*16+bias+10].(bool),
			SpreadBasisPoints:     raws[i*16+bias+11].(*big.Int),
			AdjustmentAdditive:    raws[i*16+bias+12].(bool),
			AdjustmentBasisPoints: raws[i*16+bias+13].(*big.Int),
			PriceDecimals:         raws[i*16+bias+14].(*big.Int),
			FastPrice:             raws[i*16+bias+15].(*big.Int),
			FavorFastPrice:        raws[i*16+bias+16].(bool),
		}
		state.Tokens[i].MinPrice = state.Price.getPrice(i, false)
		state.Tokens[i].MaxPrice = state.Price.getPrice(i, true)
	}

	return state
}

func (p *gambitV1Protocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.Address(), p.Abi)
	gambit := multicall.NewContract(p.gambit, abis.Erc20Abi)
	pf := multicall.NewContract(p.priceFeed, vaultPriceFeedAbi)
	fast := multicall.NewContract(p.fastPriceFeed, fastPriceFeedAbi)

	calls := []*multicall.ContractCall{
		vault.Call("isSwapEnabled"),
		vault.Call("totalTokenWeights"),
		gambit.Call("totalSupply"),
		vault.Call("stableSwapFeeBasisPoints"),
		vault.Call("swapFeeBasisPoints"),
		vault.Call("stableTaxBasisPoints"),
		vault.Call("taxBasisPoints"),
		vault.Call("mintBurnFeeBasisPoints"),
		vault.Call("hasDynamicFees"),
		pf.Call("isSecondaryPriceEnabled"),
		pf.Call("maxStrictPriceDeviation"),
		fast.Call("priceDuration"),
		fast.Call("lastUpdatedAt"),
		fast.Call("maxDeviationBasisPoints"),
	}
	if p.variantFastPriceFeed() {
		calls = append(calls, fast.Call("volBasisPoints"))
	} else {
		calls = append(calls,
			fast.Call("spreadBasisPointsIfInactive"),
			fast.Call("spreadBasisPointsIfChainError"),
			fast.Call("maxPriceUpdateDelay"),
		)
	}
	for i, token := range p.tokens {
		chainlink := multicall.NewContract(p.chainlinks[i], &abis.ChainlinkAbi)
		calls = append(calls, p.variant.calls(vault, chainlink, pf, fast, p.variantFastPriceFeed(), token.Address())...)
	}
	return calls
}

func (p *gambitV1Protocol) variantFastPriceFeed() bool {
	return p.Name() == string(name.Mycelium) // TODO Mycelium have different implementation of FastPriceFeed
}

func (p *gambitV1Protocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *gambitV1Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := big.NewInt(340_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, from, to, input), gas, nil
	}
}

func (p *gambitV1Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}

	data, _ := p.Abi.Pack("swap", from.Address(), to.Address(), receiver)
	call := b.BuildCallWithTarget(data, p.Address())
	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *gambitV1Protocol) initialize() (err error) {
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
		}
	}()

	p.Logger.Info().Msg("initialize")
	m := multicall.MulticallOfChain(p.ChainId())
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call(strings.ToLower(string(p.variant))),
		mc.Call("priceFeed"),
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	p.gambit = raws[0].(common.Address)
	p.priceFeed = raws[1].(common.Address)

	mc = multicall.NewContract(p.priceFeed, vaultPriceFeedAbi)
	calls = make([]*multicall.ContractCall, len(p.tokens)+1)
	calls[0] = mc.Call("secondaryPriceFeed")
	for i, t := range p.tokens {
		calls[i+1] = mc.Call("priceFeeds", t.Address())
	}
	ctx, cancel = config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	p.fastPriceFeed = raws[0].(common.Address)

	c, err := gambit.NewFastPriceFeedCaller(p.fastPriceFeed, p.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel = config.RpcContext()
	defer cancel()
	p.fastPriceEvents, err = c.FastPriceEvents(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	chainlinks := make([]common.Address, len(p.tokens))
	calls = make([]*multicall.ContractCall, len(p.tokens))
	for i, raw := range raws[1:] {
		chainlink := raw.(common.Address)
		chainlinks[i] = chainlink
		calls[i] = multicall.NewContract(chainlink, &abis.ChainlinkAbi).Call("aggregator") // get the underlying chainlink aggregator
	}
	p.chainlinks = chainlinks

	ctx, cancel = config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	chainlinkEvents := make([]common.Address, len(p.tokens))
	for i, raw := range raws {
		chainlinkEvents[i] = raw.(common.Address)
	}
	p.chainlinkEvents = chainlinkEvents

	p.LogSubscriberConfig.Collaterals = append([]common.Address{p.gambit, p.fastPriceEvents}, p.chainlinkEvents...)
	p.initialized.Store(true)
	return
}

func (p *gambitV1Protocol) tokenIndex(a common.Address) int {
	return slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == a })
}

func (p *gambitV1Protocol) processLog(s *gambitV1State, log *types.Log, header *types.Header) (*gambitV1State, error) {
	if log.Address != p.Address() {
		if log.Address == p.gambit && log.Topics[0] == abis.Erc20Abi.Events["Transfer"].ID {
			event := new(erc20.ERC20Transfer)
			if err := state.Unpack(event, "Transfer", abis.Erc20Abi, log); err != nil {
				return nil, err
			}
			c := s.clone()
			if event.From == constants.ZeroAddress {
				c.GambitSupply = new(big.Int).Add(c.GambitSupply, event.Value)
			} else if event.To == constants.ZeroAddress {
				c.GambitSupply = new(big.Int).Sub(c.GambitSupply, event.Value)
			}
			return c, nil
		} else if log.Address == p.fastPriceEvents && log.Topics[0] == fastPriceFeedAbi.Events["PriceUpdate"].ID {
			// handle fastPriceFeed events
			event := new(gambit.FastPriceFeedPriceUpdate)
			if err := state.Unpack(event, "PriceUpdate", fastPriceFeedAbi, log); err != nil {
				return nil, err
			}
			if i := p.tokenIndex(event.Token); i >= 0 {
				c := s.clone()
				c.Price.LastUpdatedAt = new(big.Int).SetUint64(header.Time)
				c.Price.Tokens[i].FastPrice = event.Price
				c.Tokens[i].MinPrice = c.Price.getPrice(i, false)
				c.Tokens[i].MaxPrice = c.Price.getPrice(i, true)
				return c, nil
			}
			return nil, nil
		} else if i := slices.IndexFunc(p.chainlinkEvents, func(a common.Address) bool { return a == log.Address }); i >= 0 && log.Topics[0] == constants.ChainlinkAnswerUpdatedEventId {
			// handle chainlink events
			c := s.clone()
			c.Price.Tokens[i].ChainlinkPrice = log.Topics[1].Big()
			c.Tokens[i].MinPrice = c.Price.getPrice(i, false)
			c.Tokens[i].MaxPrice = c.Price.getPrice(i, true)
			return c, nil
		}
	}

	switch log.Topics[0] {
	case p.Abi.Events["IncreaseUsdgAmount"].ID:
		event := new(gambit.VaultIncreaseUsdgAmount)
		if err := state.Unpack(event, "IncreaseUsdgAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseUsdgAmount"].ID:
		event := new(gambit.VaultDecreaseUsdgAmount)
		if err := state.Unpack(event, "DecreaseUsdgAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}
	case p.Abi.Events["IncreasePoolAmount"].ID:
		event := new(gambit.VaultIncreasePoolAmount)
		if err := state.Unpack(event, "IncreasePoolAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updatePoolAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreasePoolAmount"].ID:
		event := new(gambit.VaultDecreasePoolAmount)
		if err := state.Unpack(event, "DecreasePoolAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updatePoolAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}
	case p.Abi.Events["IncreaseReservedAmount"].ID:
		event := new(gambit.VaultIncreaseReservedAmount)
		if err := state.Unpack(event, "IncreaseReservedAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateReservedAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseReservedAmount"].ID:
		event := new(gambit.VaultDecreaseReservedAmount)
		if err := state.Unpack(event, "DecreaseReservedAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateReservedAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}

	case p.Abi.Events["IncreaseUsdmAmount"].ID:
		event := new(gambit.MetavaultIncreaseUsdmAmount)
		if err := state.Unpack(event, "IncreaseUsdmAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseUsdmAmount"].ID:
		event := new(gambit.MetavaultDecreaseUsdmAmount)
		if err := state.Unpack(event, "DecreaseUsdmAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}
	default:
		return nil, nil
	}
	return nil, nil
}
