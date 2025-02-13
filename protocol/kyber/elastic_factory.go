package kyber

import (
	"fmt"
	"math/big"
	goslices "slices"
	"strconv"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/kyber"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var DefaultKyberElasticFees = []uint64{8, 10, 20, 40, 100, 250, 300, 1000, 2000, 5000}

type elasticFees struct {
	Fees []uint64 `json:"fees"`
}

func (s *elasticFees) addFee(fee uint64) *elasticFees {
	fees := s.Fees
	if !goslices.Contains(fees, fee) {
		fees = append(fees, fee)
		return &elasticFees{Fees: fees}
	}
	return s
}

type KyberElasticProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[elasticFees]

	state         common.Address
	fees          []uint64
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	variant       int
	version       int
}

func (f *KyberElasticProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	f.EnsureBaseStatefulProtocolFactory()
	f.Initialize(0, state.StatefulInitialization[elasticFees]{State: &elasticFees{Fees: f.fees}})
}

func NewKyberElasticProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, state common.Address, fees []uint64) protocol.Factory {
	return NewKyberElasticProtocolFactoryWithVersion(ctx, name, factory, state, fees, 0, 1) // original kyberElastic factory is deprecated
}

func NewVariantKyberElasticProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, state common.Address, fees []uint64, variant variant.UniswapV3Variant) protocol.Factory {
	return NewKyberElasticProtocolFactoryWithVersion(ctx, name, factory, state, fees, int(variant), 1) // original kyberElastic factory is deprecated
}

func NewKyberElasticProtocolFactoryWithVersion(ctx protocol.Context, name name.ProtocolName, factory common.Address, state common.Address, fees []uint64, variant, version int) protocol.Factory {
	f := &KyberElasticProtocolFactory{
		state:         state,
		fees:          fees,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		variant:       variant,
		version:       version,
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(kyber.KyberElasticFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *KyberElasticProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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
		pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, fee)
		if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
			continue
		}
		if p, err := f.protocols.Get(pair); err == nil {
			ps = append(ps, p)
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

func (f *KyberElasticProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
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
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, uint64(fee), false), nil
}

func (f *KyberElasticProtocolFactory) identifier(token0 token.Token, token1 token.Token, fee uint64) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(big.NewInt(int64(fee)), 3)).Hex()
	}
	if f.version == 0 {
		return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(big.NewInt(int64(fee)), 3)).Hex()
	}
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(big.NewInt(int64(fee)), 3), math.PaddedBigBytes(big.NewInt(int64(f.version)), 3)).Hex()
}

func (f *KyberElasticProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, fee uint64, persist bool) protocol.Protocol {
	p := &kyberElasticProtocol{
		token0: token0,
		token1: token1,
		fee:    fee,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.SupportExactOutput = true
	p.Abi = abis.Get(kyber.KyberElasticPoolABI)
	p.LogSubscriberConfig.Transfers = []token.Token{token.NewPartialToken(f.ChainId(), address, 18)}

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1, fee)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *KyberElasticProtocolFactory) processLog(s *elasticFees, log *types.Log, header *types.Header) (*elasticFees, error) {
	switch log.Topics[0] {
	case f.Abi.Events["SwapFeeEnabled"].ID:
		event := new(kyber.KyberElasticFactorySwapFeeEnabled)
		if err := state.Unpack(event, "SwapFeeEnabled", f.Abi, log); err != nil {
			return nil, err
		}
		fee := event.SwapFeeUnits.Uint64()
		return s.addFee(fee), nil
	case f.Abi.Events["PoolCreated"].ID:
		event := new(kyber.KyberElasticFactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", f.Abi, log); err != nil {
			return nil, err
		}
		fee := event.SwapFeeUnits.Uint64()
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

func (f *KyberElasticProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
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
		pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, fee)
		if !f.protocols.Has(pair) && !f.nils.Has(pair) {
			calls = append(calls, c.Call("getPool", token0.Address(), token1.Address(), new(big.Int).SetUint64(fee)))
		}
	}
	return calls
}

func (f *KyberElasticProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == len(calls) {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}

		ps := make([]protocol.Protocol, 0, len(calls))
		for i, call := range calls {
			fee := call.Args()[2].(*big.Int)
			pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, fee.Uint64())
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
