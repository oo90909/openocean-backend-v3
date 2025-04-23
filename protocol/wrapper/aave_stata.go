package wrapper

import (
	"math/big"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/aave"
	"backend.v3/abis/generated/openocean"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type AaveStataProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	ctx       protocol.Context
	name      name.ProtocolName
	pool      common.Address
	version   uint8
	protocols sync.Map
}

func NewAaveStataProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, pool common.Address, version uint8) protocol.Factory {
	f := &AaveStataProtocolFactory{
		ctx:     ctx,
		name:    name,
		pool:    pool,
		version: version,
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	if version == 2 {
		f.Abi = abis.Get(aave.AaveStataV2ABI)
	} else {
		f.Abi = abis.Get(aave.AaveStataABI)
	}
	f.Flgs.Wrapping = true
	return f
}

func (f *AaveStataProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	if p, ok := f.protocols.Load(from.Address()); ok {
		p := p.(*aaveStataWrapper)
		if p.Supports(to) {
			return []protocol.Protocol{p}
		}
	} else if p, ok := f.protocols.Load(to.Address()); ok {
		p := p.(*aaveStataWrapper)
		if p.Supports(from) {
			return []protocol.Protocol{p}
		}
	}
	return nil
}

func (f *AaveStataProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if p, ok := f.protocols.Load(wrapper.Address()); ok {
		w := p.(*aaveStataWrapper)
		if w.Wrapper().Equals(wrapper) {
			return w.Underlying()
		}
	}
	return nil
}

func (f *AaveStataProtocolFactory) create(wrapper, underlying, aToken token.Token) protocol.Protocol { //wrapper=stata
	w := &aaveStataWrapper{wrapper: wrapper, asset: underlying, aToken: aToken}
	w.EnsureStatefulLogSubscriber(f.ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Flgs.Sendable = true
	w.Abi = f.Abi
	w.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
	return w
}

func (f *AaveStataProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	switch f.version {
	case 2:
		go f.registerV2Markets()
	default:
		go f.registerMarkets()
	}
}

func (f *AaveStataProtocolFactory) registerMarkets() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerMarkets()
			}()
		}
	}()

	f.Logger.Info().Msg("register all stata markets")
	c, err := aave.NewAaveStataCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	tokens, err := c.GetStaticATokens(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	f.createMarkets(tokens...)

	return
}

func (f *AaveStataProtocolFactory) registerV2Markets() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerV2Markets()
			}()
		}
	}()

	f.Logger.Info().Msg("register all stata v2 markets")
	c, err := aave.NewAaveStataV2Caller(f.Address, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	tokens, err := c.GetStataTokens(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	f.createMarkets(tokens...)

	return
}

func (f *AaveStataProtocolFactory) createMarkets(stataTokens ...common.Address) {
	var calls []*multicall.ContractCall
	var statas []common.Address
	for _, stata := range stataTokens {
		if _, ok := f.protocols.Load(stata); !ok {
			mc := multicall.NewContract(stata, f.Abi)
			calls = append(calls, mc.Call("asset"), mc.Call("aToken"))
			statas = append(statas, stata)
		}
	}

	if len(statas) > 0 {
		raws := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)

		tl := token.TokenLocatorOfChain(f.ChainId())
		for i, stata := range statas {
			wrapper, _ := tl.MustLocate(stata)
			asset, _ := tl.MustLocate(raws[i*2].(common.Address))
			aToken, _ := tl.MustLocate(raws[i*2+1].(common.Address))
			if wrapper != nil && asset != nil && aToken != nil {
				f.protocols.Store(stata, f.create(wrapper, asset, aToken))
			}
		}
	}
}

func (f *AaveStataProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["StaticTokenCreated"].ID:
		event := new(aave.AaveStataStaticTokenCreated)
		if err := state.Unpack(event, "StaticTokenCreated", f.Abi, log); err != nil {
			return nil, err
		}
		go f.createMarkets(event.StaticAToken)

	case f.Abi.Events["StataTokenCreated"].ID:
		event := new(aave.AaveStataV2StataTokenCreated)
		if err := state.Unpack(event, "StataTokenCreated", f.Abi, log); err != nil {
			return nil, err
		}
		go f.createMarkets(event.StataToken)
	}

	return nil, nil
}

type aaveStataState struct {
	Rate *big.Int `json:"r"`
}

type aaveStataWrapper struct {
	protocol.BaseStatefulProtocol[aaveStataState]

	wrapper token.Token
	asset   token.Token
	aToken  token.Token
}

func (w *aaveStataWrapper) Supports(t token.Token) bool {
	return w.asset.Equals(t) || w.wrapper.Equals(t) || w.aToken.Equals(t)
}

func (w *aaveStataWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &aaveStataState{
		Rate: raws[0].(*big.Int),
	}
}

func (w *aaveStataWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(w.Factory().(*AaveStataProtocolFactory).pool, v3PoolAbi)
	return []*multicall.ContractCall{
		mc.Call("getReserveNormalizedIncome", w.asset.Address()),
	}
}

func (w *aaveStataWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := w.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(w, 340_000)
	if !args.PrevSupportExactOutput() {
		var v struct{}
		args.Values()[protocol.InvalidateExactOutput] = v
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		if from.Equals(w.wrapper) {
			output = output.Mul(output, state.Rate).Div(output, constants.BigPows[27])
		} else {
			output = output.Mul(output, constants.BigPows[27]).Div(output, state.Rate)
		}

		return output, gas, nil
	}
}

func (w *aaveStataWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := w.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	owner := b.Request.Caller

	var data []byte
	var approve openocean.IOpenOceanCallerCallDescription
	var approveBias *big.Int
	if w.Factory().(*AaveStataProtocolFactory).version == 2 {
		if from.Equals(w.wrapper) {
			if to.Equals(w.asset) {
				data, _ = w.Abi.Pack("redeem", amount, receiver, owner)
			} else {
				data, _ = w.Abi.Pack("redeemATokens", amount, receiver, owner)
			}
		} else if to.Equals(w.wrapper) {
			approve, approveBias = b.SafeApproveCall(from, w.Address(), amount)
			if from.Equals(w.asset) {
				data, _ = w.Abi.Pack("deposit", amount, receiver)
			} else {
				data, _ = w.Abi.Pack("depositATokens", amount, receiver)
			}
		}
	} else {
		if from.Equals(w.wrapper) {
			if to.Equals(w.asset) {
				data, _ = w.Abi.Pack("redeem0", amount, receiver, owner, true)
			} else {
				data, _ = w.Abi.Pack("redeem0", amount, receiver, owner, false)
			}
		} else if to.Equals(w.wrapper) {
			approve, approveBias = b.SafeApproveCall(from, w.Address(), amount)
			if from.Equals(w.asset) {
				data, _ = w.Abi.Pack("deposit", amount, receiver, uint16(0), true)
			} else {
				data, _ = w.Abi.Pack("deposit", amount, receiver, uint16(0), false)
			}
		}
	}
	call := b.BuildCallWithTarget(data, w.Address())
	bias := big.NewInt(4)

	if from.Equals(w.wrapper) {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, constants.BigZero)
		}
	} else {
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (w *aaveStataWrapper) Underlying() token.Token {
	return w.asset
}

func (w *aaveStataWrapper) Wrapper() token.Token {
	return w.wrapper
}
