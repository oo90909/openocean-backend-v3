package algebra

import (
	"cmp"
	"fmt"
	goslices "slices"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/algebra"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	V19StateMulticallAbi = abis.Get(algebra.AlgebraV19StateMulticallABI)
	// SpiritV3StateMultciallAbi = abis.Get(algebra.SpiritV3StateMulticallABI)
)

type Config struct {
	Variant             variant.UniswapV3Variant
	StateMulticall      common.Address
	StateMulticallAbi   *abi.ABI
	StatePoolNormalizer func(result any, flatTicks bool) *poolState
	FlatTicks           bool
	Deployer            common.Address // custome deployer of Blackhole
	FullState           bool
}

type pivot struct {
	TickBitmap []entities.TickBitmapMapping
	Ticks      []entities.TickMapping
}

var (
	AlgebraStatePoolNormalizer func(result any, flatTicks bool) *poolState = func(result any, flatTicks bool) *poolState {
		pool := new(algebra.IAlgebraStateMulticallStateResult)
		pool = abi.ConvertType(result, pool).(*algebra.IAlgebraStateMulticallStateResult)

		p := new(pivot)
		p = abi.ConvertType(struct {
			TickBitmap []algebra.IAlgebraStateMulticallTickBitMapMappings
			Ticks      []algebra.IAlgebraStateMulticallTickInfoMappings
		}{
			TickBitmap: pool.TickBitmap,
			Ticks:      pool.Ticks,
		}, p).(*pivot)

		goslices.SortStableFunc(p.TickBitmap, func(a, b entities.TickBitmapMapping) int { return cmp.Compare(a.Index, b.Index) })
		goslices.SortStableFunc(p.Ticks, func(a, b entities.TickMapping) int { return a.Index.Cmp(b.Index) })

		state := &poolState{
			PoolState: &entities.PoolState{
				Liquidity:   pool.Liquidity,
				TickSpacing: pool.TickSpacing,
				TickBitmap:  entities.AsTickBitmap(p.TickBitmap),
				Ticks:       entities.AsTicks(p.Ticks),
				FlatTicks:   flatTicks,
			},
			Fees: []uint64{uint64(pool.GlobalState.Fee)},
		}
		state.Slot0.SqrtPriceX96 = pool.GlobalState.Price
		state.Slot0.Tick = pool.GlobalState.Tick

		return state
	}

	AlgebraV19StatePoolNormalizer func(result any, flatTicks bool) *poolState = func(result any, flatTicks bool) *poolState {
		pool := new(algebra.IAlgebraV19StateMulticallStateResult)
		pool = abi.ConvertType(result, pool).(*algebra.IAlgebraV19StateMulticallStateResult)

		p := new(pivot)
		p = abi.ConvertType(struct {
			TickBitmap []algebra.IAlgebraV19StateMulticallTickBitMapMappings
			Ticks      []algebra.IAlgebraV19StateMulticallTickInfoMappings
		}{
			TickBitmap: pool.TickBitmap,
			Ticks:      pool.Ticks,
		}, p).(*pivot)

		goslices.SortStableFunc(p.TickBitmap, func(a, b entities.TickBitmapMapping) int { return cmp.Compare(a.Index, b.Index) })
		goslices.SortStableFunc(p.Ticks, func(a, b entities.TickMapping) int { return a.Index.Cmp(b.Index) })

		state := &poolState{
			PoolState: &entities.PoolState{
				Liquidity:   pool.Liquidity,
				TickSpacing: pool.TickSpacing,
				TickBitmap:  entities.AsTickBitmap(p.TickBitmap),
				Ticks:       entities.AsTicks(p.Ticks),
				FlatTicks:   flatTicks,
			},
			Fees: []uint64{uint64(pool.GlobalState.FeeZto), uint64(pool.GlobalState.FeeOtz)},
		}
		state.Slot0.SqrtPriceX96 = pool.GlobalState.Price
		state.Slot0.Tick = pool.GlobalState.Tick

		return state
	}

	// SpiritV3StatePoolNormalizer func(result any, flatTicks bool) *poolState = func(result any, flatTicks bool) *poolState {
	// 	pool := new(algebra.ISpiritV3StateMulticallStateResult)
	// 	pool = abi.ConvertType(result, pool).(*algebra.ISpiritV3StateMulticallStateResult)

	// 	p := new(pivot)
	// 	p = abi.ConvertType(struct {
	// 		TickBitmap []algebra.ISpiritV3StateMulticallTickBitMapMappings
	// 	}{
	// 		TickBitmap: pool.TickBitmap,
	// 	}, p).(*pivot)

	// 	var ticks entities.Ticks
	// 	for i := range pool.Ticks {
	// 		tick := &pool.Ticks[i]
	// 		ticks = append(ticks, entities.TickMapping{
	// 			Index: tick.Index,
	// 			Value: entities.Tick{
	// 				LiquidityGross: tick.Value.LiquidityTotal,
	// 				LiquidityNet:   tick.Value.LiquidityDelta,
	// 			},
	// 		})
	// 	}

	// 	state := &poolState{
	// 		PoolState: &entities.PoolState{
	// 			Liquidity:   pool.Liquidity,
	// 			TickSpacing: pool.TickSpacing,
	// 			TickBitmap:  p.TickBitmap,
	// 			Ticks:       ticks,
	// 			FlatTicks:   flatTicks,
	// 		},
	// 		Fees: []uint64{uint64(pool.GlobalState.LastFee)},
	// 	}
	// 	state.Slot0.SqrtPriceX96 = pool.GlobalState.Price
	// 	// the tick fetched could be inaccurate, so we need to calculate it
	// 	tick, _ := umath.GetTickAtSqrtRatio(pool.GlobalState.Price)
	// 	state.Slot0.Tick = big.NewInt(int64(tick))

	// 	return state
	// }
)

type AlgebraProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	config        Config
	disabled      set.Set[string]
}

func NewAlgebraProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, config Config) *AlgebraProtocolFactory {
	f := &AlgebraProtocolFactory{
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		config:        config,
		disabled:      set.NewMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	if config.Deployer == constants.ZeroAddress {
		f.EnsureBaseFactory(ctx, factory, name)
	} else {
		f.EnsureBaseFactoryWithId(ctx, factory, name, config.Deployer.Hex())
	}
	f.Abi = abis.Get(algebra.AlgebraFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *AlgebraProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
	if err != nil {
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Str("token0", token0.Hex()).
				Str("token1", token1.Hex()).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	if f.disabled.Has(p.Id()) {
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *AlgebraProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(parts[0]))
	token1, _ := tl.Locate(common.HexToAddress(parts[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddressHex
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, false), nil
}

func (f *AlgebraProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, persist bool) *algebraProtocol {
	p := &algebraProtocol{
		token0: token0,
		token1: token1,
		config: &f.config,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.SupportExactOutput = true
	p.Abi = abis.Get(algebra.AlgebraPoolABI)

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *AlgebraProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	if deployer := f.config.Deployer; deployer != constants.ZeroAddress {
		return crypto.Keccak256Hash(deployer.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
	}
	return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
}

func (f *AlgebraProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["Pool"].ID && f.config.Deployer == constants.ZeroAddress {
		event := new(algebra.AlgebraFactoryPool)
		if err := state.Unpack(event, "Pool", f.Abi, log); err != nil {
			return nil, err
		}
		f.addProtocol(event.Token0, event.Token1, event.Pool)
		return nil, nil
	}
	if log.Topics[0] == f.Abi.Events["CustomPool"].ID && f.config.Deployer.Hash() == log.Topics[1] {
		event := new(algebra.AlgebraFactoryCustomPool)
		if err := state.Unpack(event, "CustomPool", f.Abi, log); err != nil {
			return nil, err
		}
		f.addProtocol(event.Token0, event.Token1, event.Pool)
		return nil, nil
	}

	return nil, nil
}

func (f *AlgebraProtocolFactory) addProtocol(token0, token1, pool common.Address) {
	pair := fmt.Sprintf("%s%s%s", token0, constants.PairSep, token1)
	go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
		defer f.nils.Remove(pair)

		tl := token.TokenLocatorOfChain(f.ChainId())
		token0, err := tl.MustLocate(token0)
		if err != nil {
			return nil, err
		}
		token1, err := tl.MustLocate(token1)
		if err != nil {
			return nil, err
		}
		p := f.createProtocol(pool, token0, token1, true)
		return p, nil
	})
}

func (f *AlgebraProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	if deployer := f.config.Deployer; deployer != constants.ZeroAddress {
		return []*multicall.ContractCall{c.Call("customPoolByPair", deployer, token0.Address(), token1.Address())}
	}
	return []*multicall.ContractCall{c.Call("poolByPair", token0.Address(), token1.Address())}
}

func (f *AlgebraProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
		address, ok := results[0].(common.Address)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			defer f.nilsInStorage.Remove(pair)
			if address == constants.ZeroAddress {
				f.nils.Add(pair)
				return nil
			} else {
				p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(address, token0, token1, true), nil
				})
				return []protocol.Protocol{p}
			}
		}
	}
	return nil
}

func (f *AlgebraProtocolFactory) Disable(pools ...common.Address) *AlgebraProtocolFactory {
	for _, pool := range pools {
		f.disabled.Add(pool.Hex())
	}
	return f
}
