package wrapper

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/aave"
	"backend.v3/abis/generated/openocean"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	v2PoolAbi = abis.Get(aave.AaveV2PoolABI)
	v3PoolAbi = abis.Get(aave.AaveV3PoolABI)
)

type AaveProtocolFactory struct {
	protocol.BaseWrappingFactory

	ctx       protocol.Context
	name      name.ProtocolName
	pool      common.Address
	version   uint8
	protocols *cache.LoadableSimpleCache[common.Address, protocol.Protocol]
}

func NewAaveProtocolFactory(ctx protocol.Context, name name.ProtocolName, pool common.Address, version uint8) protocol.Factory {
	f := &AaveProtocolFactory{
		ctx:       ctx,
		name:      name,
		pool:      pool,
		version:   version,
		protocols: cache.NewLoadableSimpleCache[common.Address, protocol.Protocol](nil),
	}
	f.Flgs.Wrapping = true
	f.Logger = ctx.ChainId().Logger().With().Str("factory", f.ProtocolName()).Str("id", f.Id()).Logger()
	return f
}

func (f *AaveProtocolFactory) Context() protocol.Context {
	return f.ctx
}

func (f *AaveProtocolFactory) ChainId() chain.ChainId {
	return f.ctx.ChainId()
}

func (f *AaveProtocolFactory) Id() string {
	return f.pool.Hex()
}

func (f *AaveProtocolFactory) ProtocolName() string {
	return string(f.name)
}

func (f *AaveProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if to.Equals(f.UnderlyingOf(from)) {
		p, _ := f.protocols.GetOrLoad(to.Address(), func(_ common.Address) (protocol.Protocol, error) {
			return f.create(to, from), nil
		})
		return []protocol.Protocol{p}
	} else if from.Equals(f.UnderlyingOf(to)) {
		p, _ := f.protocols.GetOrLoad(from.Address(), func(_ common.Address) (protocol.Protocol, error) {
			return f.create(from, to), nil
		})
		return []protocol.Protocol{p}
	}
	return nil
}

func (f *AaveProtocolFactory) create(underlying, wrapper token.Token) protocol.Protocol {
	w := &aaveWrapper{underlying: underlying, wrapper: wrapper}
	switch f.version {
	case 2:
		w.abi = v2PoolAbi
	case 3:
		w.abi = v3PoolAbi
	default:
		panic("unsupported Aave version")
	}
	w.EnsureBaseProtocol(f, wrapper.Address())
	w.Flgs.SupportExactOutput = true
	w.Flgs.Sendable = true
	return w
}

func (f *AaveProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	switch f.version {
	case 2:
		go f.registerV2Markets()
	case 3:
		go f.registerV3Markets()
	default:
		panic("unsupported Aave version")
	}
}

func (f *AaveProtocolFactory) registerV2Markets() (err error) {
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
				time.Sleep(time.Hour) // auto refresh after an hour
				f.registerV2Markets()
			}()
		}
	}()

	f.Logger.Info().Msg("register all markets")
	c, err := aave.NewAaveV2PoolCaller(f.pool, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	reserves, err := c.GetReservesList(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	if len(reserves) > 0 {
		current := set.NewMapSet[common.Address]()
		f.Wrappings.Range(func(key, _ any) bool {
			current.Add(key.(common.Address))
			return true
		})

		mc := multicall.NewContract(f.pool, v2PoolAbi)
		calls := make([]*multicall.ContractCall, len(reserves))
		for i, r := range reserves {
			calls[i] = mc.Call("getReserveData", r)
		}
		results := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
		tl := token.TokenLocatorOfChain(f.ChainId())
		var underlying token.Token
		for i, result := range results {
			if result == nil {
				continue
			}
			data := abi.ConvertType(result, new(aave.DataTypesReserveData)).(*aave.DataTypesReserveData)
			if _, ok := f.Wrappings.Load(data.ATokenAddress); ok {
				current.Remove(data.ATokenAddress)
				continue
			}
			underlying, err = tl.Locate(reserves[i])
			if err != nil {
				continue
			}
			f.Wrappings.Store(data.ATokenAddress, underlying)
		}

		current.Range(func(key common.Address) bool {
			f.Wrappings.Delete(key)
			return true
		})
	}

	return
}

func (f *AaveProtocolFactory) registerV3Markets() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerV3Markets()
			}()
		} else {
			go func() {
				time.Sleep(time.Hour) // auto refresh after an hour
				f.registerV3Markets()
			}()
		}
	}()

	f.Logger.Info().Msg("register all markets")
	c, err := aave.NewAaveV3PoolCaller(f.pool, f.Context().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	reserves, err := c.GetReservesList(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	if len(reserves) > 0 {
		current := set.NewMapSet[common.Address]()
		f.Wrappings.Range(func(key, _ any) bool {
			current.Add(key.(common.Address))
			return true
		})

		mc := multicall.NewContract(f.pool, v3PoolAbi)
		calls := make([]*multicall.ContractCall, len(reserves))
		for i, r := range reserves {
			calls[i] = mc.Call("getReserveData", r)
		}
		results := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
		tl := token.TokenLocatorOfChain(f.ChainId())
		var underlying token.Token
		for i, result := range results {
			if result == nil {
				continue
			}
			data := abi.ConvertType(result, new(aave.DataTypesV3ReserveData)).(*aave.DataTypesV3ReserveData)
			if _, ok := f.Wrappings.Load(data.ATokenAddress); ok {
				current.Remove(data.ATokenAddress)
				continue
			}
			underlying, err = tl.Locate(reserves[i])
			if err != nil {
				continue
			}
			f.Wrappings.Store(data.ATokenAddress, underlying)
		}

		current.Range(func(key common.Address) bool {
			f.Wrappings.Delete(key)
			return true
		})
	}

	return
}

type aaveWrapper struct {
	protocol.BaseProtocol

	underlying token.Token
	wrapper    token.Token
	abi        *abi.ABI
}

func (w *aaveWrapper) Supports(t token.Token) bool {
	return w.underlying.Equals(t) || w.wrapper.Equals(t)
}

func (w *aaveWrapper) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	gas := big.NewInt(270_000) // TODO gas price
	if !args.PrevSupportExactOutput() {
		var v struct{}
		args.Values()[protocol.InvalidateExactOutput] = v
	}
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) { return input, gas, nil }
}

func (w *aaveWrapper) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, _ := b.SingleAndDirectRoute()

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

	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	pool := w.Factory().(*AaveProtocolFactory).pool
	approve, approveBias := b.SafeApproveCall(from, pool, amount)
	var data []byte
	if from.Equals(w.underlying) {
		data, _ = w.abi.Pack("deposit", w.underlying.Address(), amount, receiver, uint16(0))
	} else {
		data, _ = w.abi.Pack("withdraw", w.underlying.Address(), amount, receiver)
	}
	call := b.BuildCallWithTarget(data, pool)
	bias := big.NewInt(4 + 32)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (w *aaveWrapper) Underlying() token.Token {
	return w.underlying
}

func (w *aaveWrapper) Wrapper() token.Token {
	return w.wrapper
}
