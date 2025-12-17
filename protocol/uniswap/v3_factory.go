package uniswap

import (
	"cmp"
	"fmt"
	"math/big"
	goslices "slices"
	"strconv"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/constants/chain"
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
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	UniswapV3FactoryAbi        = abis.Get(uniswap.UniswapV3FactoryABI)
	UniswapV3PoolAbi           = abis.Get(uniswap.UniswapV3PoolABI)
	PancakeV3StateMulticallAbi = abis.Get(uniswap.PancakeV3StateMulticallABI)

	CanonicalFactoryAbi = abis.Get(uniswap.CanonicalFactoryABI)

	SolidlyV3FactoryAbi = abis.Get(uniswap.SolidlyV3FactoryABI)
	SolidlyV3PoolAbi    = abis.Get(uniswap.SolidlyV3PoolABI)
)

var (
	LowestFee uint64 = 100
	LowFee    uint64 = 500
	MediumFee uint64 = 3000
	HighFee   uint64 = 10000
)

var (
	DefaultV3Fees        = []uint64{LowestFee, LowFee, MediumFee, HighFee}
	DefaultPancakeV3Fees = []uint64{LowestFee, LowFee, 2500, HighFee}
)

type V3Config struct {
	Variant             variant.UniswapV3Variant
	StateMulticall      common.Address
	StateMulticallAbi   *abi.ABI
	StatePoolNormalizer func(result any) *entities.PoolState
	Fee                 *Fee // reuse to get overwritten fee
}

type pivot struct {
	TickBitmap []entities.TickBitmapMapping
	Ticks      []entities.TickMapping
}

var (
	UniswapV3StatePoolNormalizer = func(result any) *entities.PoolState {
		pool := new(uniswap.IUniswapV3StateMulticallStateResult)
		pool = abi.ConvertType(result, pool).(*uniswap.IUniswapV3StateMulticallStateResult)

		p := new(pivot)
		p = abi.ConvertType(struct {
			TickBitmap []uniswap.IUniswapV3StateMulticallTickBitMapMappings
			Ticks      []uniswap.IUniswapV3StateMulticallTickInfoMappings
		}{
			TickBitmap: pool.TickBitmap,
			Ticks:      pool.Ticks,
		}, p).(*pivot)

		goslices.SortStableFunc(p.TickBitmap, func(a, b entities.TickBitmapMapping) int { return cmp.Compare(a.Index, b.Index) })
		goslices.SortStableFunc(p.Ticks, func(a, b entities.TickMapping) int { return a.Index.Cmp(b.Index) })

		state := &entities.PoolState{
			Liquidity:   pool.Liquidity,
			TickSpacing: pool.TickSpacing,
			TickBitmap:  entities.AsTickBitmap(p.TickBitmap),
			Ticks:       entities.AsTicks(p.Ticks),
		}
		state.Slot0.SqrtPriceX96 = pool.Slot0.SqrtPriceX96
		state.Slot0.Tick = pool.Slot0.Tick

		return state
	}

	PancakeV3StatePoolNormalizer = func(result any) *entities.PoolState {
		pool := new(uniswap.IPancakeV3StateMulticallStateResult)
		pool = abi.ConvertType(result, pool).(*uniswap.IPancakeV3StateMulticallStateResult)

		p := new(pivot)
		p = abi.ConvertType(struct {
			TickBitmap []uniswap.IPancakeV3StateMulticallTickBitMapMappings
			Ticks      []uniswap.IPancakeV3StateMulticallTickInfoMappings
		}{
			TickBitmap: pool.TickBitmap,
			Ticks:      pool.Ticks,
		}, p).(*pivot)

		goslices.SortStableFunc(p.TickBitmap, func(a, b entities.TickBitmapMapping) int { return cmp.Compare(a.Index, b.Index) })
		goslices.SortStableFunc(p.Ticks, func(a, b entities.TickMapping) int { return a.Index.Cmp(b.Index) })

		state := &entities.PoolState{
			Liquidity:   pool.Liquidity,
			TickSpacing: pool.TickSpacing,
			TickBitmap:  entities.AsTickBitmap(p.TickBitmap),
			Ticks:       entities.AsTicks(p.Ticks),
		}
		state.Slot0.SqrtPriceX96 = pool.Slot0.SqrtPriceX96
		state.Slot0.Tick = pool.Slot0.Tick

		return state
	}
)

type uniswapV3Fees struct {
	Fees []uint64 `json:"fees"`
}

func (s *uniswapV3Fees) addFee(fee uint64) *uniswapV3Fees {
	fees := s.Fees
	if !goslices.Contains(fees, fee) {
		fees = append(fees, fee)
		return &uniswapV3Fees{Fees: fees}
	}
	return s
}

type UniswapV3ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[uniswapV3Fees]

	fees          []uint64
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	config        V3Config
	disabled      set.Set[string]
}

func (f *UniswapV3ProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	f.EnsureBaseStatefulProtocolFactory()
	f.Initialize(0, state.StatefulInitialization[uniswapV3Fees]{State: &uniswapV3Fees{Fees: f.fees}})
}

func NewUniswapV3ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, fees []uint64, abi *abi.ABI, config V3Config) *UniswapV3ProtocolFactory {
	f := &UniswapV3ProtocolFactory{
		fees:          fees,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		config:        config,
		disabled:      set.NewMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *UniswapV3ProtocolFactory) Disable(pools ...common.Address) *UniswapV3ProtocolFactory {
	for _, pool := range pools {
		f.disabled.Add(pool.Hex())
	}
	return f
}

func (f *UniswapV3ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	fees := f.StaleState().Fees
	ps := make([]protocol.Protocol, 0, len(fees))
	for _, fee := range fees {
		pair := strings.Join([]string{token0.Hex(), token1.Hex(), strconv.Itoa(int(fee))}, constants.PairSep)
		if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
			continue
		}
		if p, err := f.protocols.Get(pair); err == nil {
			if !f.disabled.Has(p.Id()) {
				ps = append(ps, p)
			}
		} else if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token0", token0.Address()).
				Stringer("token1", token1.Address()).
				Uint64("fee", fee).
				Err(err).
				Msg("failed to get protocol")
		}
	}

	return ps
}

func (f *UniswapV3ProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(parts[0]))
	token1, _ := tl.Locate(common.HexToAddress(parts[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	fee, _ := strconv.Atoi(parts[2])

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1, uint64(fee)))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		if f.ChainId() == chain.Optimism && stored[0].Id == common.HexToAddress("0xbbfbA05C1ABD4fAE3465DC3e1Fa414e10c38a93e").Hex() && fee == 100 {
			// TODO skip dirty SolidlyV3/op pools
			return true
		}
		return e.Id == constants.ZeroAddressHex
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[len(stored)-1].Id), token0, token1, uint64(fee), false), nil
}

func (f *UniswapV3ProtocolFactory) identifier(token0 token.Token, token1 token.Token, fee uint64) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(new(big.Int).SetUint64(fee), 3)).Hex()
}

func (f *UniswapV3ProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, fee uint64, persist bool) protocol.Protocol {
	p := &uniswapV3Protocol{
		token0: token0,
		token1: token1,
		fee:    fee,
		config: &f.config,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	if p.config.Variant == variant.NoVariant {
		p.Abi = SolidlyV3PoolAbi
	} else {
		p.Flgs.SupportExactOutput = true
		p.Abi = abis.Get(uniswap.UniswapV3PoolABI)
	}

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1, fee)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	if p.config.Variant == variant.NoVariant {
		return &solidlyV3Protocol{p}
	} else if p.Address() == AEROSTRAT_POOL {
		return &aeroV3Protocol{p}
	}
	return p
}

func (f *UniswapV3ProtocolFactory) processLog(s *uniswapV3Fees, log *types.Log, header *types.Header) (*uniswapV3Fees, error) {
	switch log.Topics[0] {
	case UniswapV3FactoryAbi.Events["FeeAmountEnabled"].ID:
		event := new(uniswap.UniswapV3FactoryFeeAmountEnabled)
		if err := state.Unpack(event, "FeeAmountEnabled", UniswapV3FactoryAbi, log); err != nil {
			return nil, err
		}
		fee := event.Fee.Uint64()
		if f.Abi == SolidlyV3FactoryAbi {
			fee = event.TickSpacing.Uint64()
		}
		return s.addFee(fee), nil
	case UniswapV3FactoryAbi.Events["PoolCreated"].ID:
		event := new(uniswap.UniswapV3FactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", UniswapV3FactoryAbi, log); err != nil {
			return nil, err
		}
		fee := event.Fee.Uint64()
		if f.Abi == SolidlyV3FactoryAbi && f.config.Variant != variant.NoVariant {
			fee = event.TickSpacing.Uint64()
		}
		pair := fmt.Sprintf("%s%s%s%s%d", event.Token0, constants.PairSep, event.Token1, constants.PairSep, fee)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.MustLocate(event.Token0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.MustLocate(event.Token1)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Pool, token0, token1, fee, true)
			return p, nil
		})
		return s.addFee(fee), nil

	case CanonicalFactoryAbi.Events["TickSpacingEnabled"].ID:
		event := new(uniswap.CanonicalFactoryTickSpacingEnabled)
		if err := state.Unpack(event, "TickSpacingEnabled", CanonicalFactoryAbi, log); err != nil {
			return nil, err
		}
		fee := event.TickSpacing.Uint64()
		return s.addFee(fee), nil
	case CanonicalFactoryAbi.Events["PoolCreated"].ID:
		event := new(uniswap.CanonicalFactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", CanonicalFactoryAbi, log); err != nil {
			return nil, err
		}
		fee := event.TickSpacing.Uint64()
		pair := fmt.Sprintf("%s%s%s%s%d", event.Token0, constants.PairSep, event.Token1, constants.PairSep, fee)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.MustLocate(event.Token0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.MustLocate(event.Token1)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Pool, token0, token1, fee, true)
			return p, nil
		})
		return s.addFee(fee), nil

	default:
		return nil, nil
	}
}

func (f *UniswapV3ProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	fees := f.StaleState().Fees
	calls := make([]*multicall.ContractCall, 0, len(fees))
	c := multicall.NewContract(f.Address, f.Abi)
	for _, fee := range fees {
		pair := strings.Join([]string{token0.Hex(), token1.Hex(), strconv.Itoa(int(fee))}, constants.PairSep)
		if !f.protocols.Has(pair) && !f.nils.Has(pair) {
			calls = append(calls, c.Call("getPool", token0.Address(), token1.Address(), new(big.Int).SetUint64(fee)))
		}
	}
	return calls
}

func (f *UniswapV3ProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == len(calls) {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}

		ps := make([]protocol.Protocol, 0, len(calls))
		for i, call := range calls {
			fee := call.Args()[2].(*big.Int)
			pair := strings.Join([]string{token0.Hex(), token1.Hex(), fee.String()}, constants.PairSep)
			address, ok := results[i].(common.Address)
			// if not convertible, it means the rpc error occurred so try update the state next round
			if ok {
				if address == constants.ZeroAddress {
					f.nils.Add(pair)
				} else {
					p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
						return f.createProtocol(address, token0, token1, fee.Uint64(), true), nil
					})
					ps = append(ps, p)
				}
				f.nilsInStorage.Remove(pair)
			}
		}
		return ps
	}
	return nil
}
