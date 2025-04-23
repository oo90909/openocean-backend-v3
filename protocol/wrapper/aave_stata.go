package wrapper

import (
	"math/big"
	"strings"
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
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	stataAbi   = abis.Get(aave.AaveStataABI)
	stataV2Abi = abis.Get(aave.AaveStataV2ABI)
	PoolAbi, _ = abi.JSON(strings.NewReader(`[{
		"inputs": [
			{
				"internalType": "address",
				"name": "asset",
				"type": "address"
			}
		],
		"name": "getReserveNormalizedIncome",
		"outputs": [
			{
				"internalType": "uint256",
				"name": "",
				"type": "uint256"
			}
		],
		"stateMutability": "view",
		"type": "function"
	}]`))
)

type AaveStataProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	ctx       protocol.Context
	name      name.ProtocolName
	factory   common.Address
	pool      common.Address
	version   uint8
	protocols sync.Map
}

func NewAaveStataProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, pool common.Address, version uint8) protocol.Factory {
	f := &AaveStataProtocolFactory{
		ctx:     ctx,
		name:    name,
		factory: factory,
		pool:    pool,
		version: version,
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	if version == 2 {
		f.Abi = stataV2Abi
	} else {
		f.Abi = stataAbi
	}
	f.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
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

func (f *AaveStataProtocolFactory) create(wrapper, underlying, aToken token.Token) protocol.Protocol { //wrapper=stata
	w := &aaveStataWrapper{wrapper: wrapper, underlying: underlying, aToken: aToken}
	w.EnsureStatefulLogSubscriber(f.ctx, []common.Address{wrapper.Address()}, nil)
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Flgs.Sendable = true
	w.Abi = f.Abi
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
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.registerMarkets()
			}()
		}
	}()

	f.Logger.Info().Msg("register all stata markets")
	c, err := aave.NewAaveStataCaller(f.factory, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	staticATokens, err := c.GetStaticATokens(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	f.createMarkets(staticATokens)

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
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.registerV2Markets()
			}()
		}
	}()

	f.Logger.Info().Msg("register all statav2 markets")
	c, err := aave.NewAaveStataV2Caller(f.factory, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	stataTokens, err := c.GetStataTokens(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	f.createMarkets(stataTokens)
	return
}

func (f *AaveStataProtocolFactory) createMarkets(staticATokens []common.Address) (err error) {

	if len(staticATokens) > 0 {

		var calls []*multicall.ContractCall
		var newStataTokens []common.Address
		for _, r := range staticATokens {

			if _, ok := f.protocols.Load(r); ok {
				continue
			}
			newStataTokens = append(newStataTokens, r)
			mc := multicall.NewContract(r, stataAbi)
			calls = append(calls, mc.Call("asset"))
			calls = append(calls, mc.Call("aToken"))
		}
		results := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)

		tl := token.TokenLocatorOfChain(f.ChainId())
		for i := range len(newStataTokens) {
			staticTokenAddress := newStataTokens[i]

			asset := results[i*2].(common.Address)
			aTokenAddress := results[i*2+1].(common.Address)
			underlying, err := tl.Locate(asset)
			if err != nil {
				continue
			}
			aToken, err := tl.Locate(aTokenAddress)
			if err != nil {
				continue
			}
			staticToken, err := tl.Locate(staticTokenAddress)
			if err != nil {
				continue
			}

			f.protocols.Store(staticTokenAddress, f.create(staticToken, underlying, aToken))
		}
	}
	return
}

func (f *AaveStataProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["StaticTokenCreated"].ID {
		event := new(aave.AaveStataStaticTokenCreated)
		if err := state.Unpack(event, "StaticTokenCreated", f.Abi, log); err != nil {
			return nil, err
		}
		staticAddress := event.StaticAToken

		if _, ok := f.protocols.Load(staticAddress); !ok {
			f.createMarkets([]common.Address{staticAddress})
		}
	} else if log.Topics[0] == f.Abi.Events["StataTokenCreated"].ID {
		event := new(aave.AaveStataV2StataTokenCreated)
		if err := state.Unpack(event, "StataTokenCreated", f.Abi, log); err != nil {
			return nil, err
		}
		stataAddress := event.StataToken

		if _, ok := f.protocols.Load(stataAddress); !ok {
			f.createMarkets([]common.Address{stataAddress})
		}
	}

	return nil, nil
}

type aaveStataState struct {
	Rate *big.Int `json:"r"`
}

type aaveStataWrapper struct {
	protocol.BaseStatefulProtocol[aaveStataState]

	wrapper    token.Token
	underlying token.Token
	aToken     token.Token
}

func (w *aaveStataWrapper) Supports(t token.Token) bool {
	return w.underlying.Equals(t) || w.wrapper.Equals(t) || w.aToken.Equals(t)
}

func (w *aaveStataWrapper) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &aaveStataState{
		Rate: raws[0].(*big.Int),
	}
}

func (w *aaveStataWrapper) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(w.Factory().(*AaveStataProtocolFactory).pool, &PoolAbi)
	return []*multicall.ContractCall{
		mc.Call("getReserveNormalizedIncome", w.underlying.Address()),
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
	rate := state.Rate
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		if from.Equals(w.wrapper) {
			output = output.Mul(output, rate).Div(output, constants.BigPows[27])
		} else {
			output = output.Mul(output, constants.BigPows[27]).Div(output, rate)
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

	var approve openocean.IOpenOceanCallerCallDescription
	var approveBias *big.Int
	var data []byte

	if w.Factory().(*AaveStataProtocolFactory).version == 2 {
		if from.Equals(w.wrapper) {
			if to.Equals(w.underlying) {
				data, _ = w.Abi.Pack("redeem", amount, receiver, owner)
			} else {
				data, _ = w.Abi.Pack("redeemATokens", amount, receiver, owner)
			}
		} else if to.Equals(w.wrapper) {
			approve, approveBias = b.SafeApproveCall(from, w.Address(), amount)
			if from.Equals(w.underlying) {
				data, _ = w.Abi.Pack("deposit", amount, receiver)
			} else {
				data, _ = w.Abi.Pack("depositATokens", amount, receiver)
			}
		}
	} else {
		if from.Equals(w.wrapper) {
			if to.Equals(w.underlying) {
				data, _ = w.Abi.Pack("redeem0", amount, receiver, owner, true)
			} else {
				data, _ = w.Abi.Pack("redeem0", amount, receiver, owner, false)
			}
		} else if to.Equals(w.wrapper) {
			approve, approveBias = b.SafeApproveCall(from, w.Address(), amount)
			if from.Equals(w.underlying) {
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
	return w.underlying
}

func (w *aaveStataWrapper) Wrapper() token.Token {
	return w.wrapper
}
