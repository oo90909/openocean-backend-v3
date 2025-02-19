package izumi

import (
	"fmt"
	"math/big"
	goslices "slices"
	"strconv"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/izumi"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	DefaultFees  = []uint64{100, 400, 2000, 10000}
	ExtendedFees = []uint64{100, 400, 500, 2000, 3000, 10000}

	legacyPoolAbi = abis.Get(izumi.IzumiLegacyPoolABI)
	poolAbi       = abis.Get(izumi.IzumiPoolABI)
)

type izumiFees struct {
	Fees []uint64 `json:"fees"`
}

func (s *izumiFees) addFee(fee uint64) *izumiFees {
	fees := s.Fees
	if !goslices.Contains(fees, fee) {
		fees = append(fees, fee)
		return &izumiFees{Fees: fees}
	}
	return s
}

type IzumiProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[izumiFees]

	orderLens     common.Address
	fees          []uint64
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	legacy        bool
}

func (f *IzumiProtocolFactory) AfterRegistered(_ protocol.FactoryRegistry) {
	f.EnsureBaseStatefulProtocolFactory()
	f.Initialize(0, state.StatefulInitialization[izumiFees]{State: &izumiFees{Fees: f.fees}})
}

func NewIzumiProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, orderLens common.Address, fees []uint64) protocol.Factory {
	f := &IzumiProtocolFactory{
		orderLens:     orderLens,
		fees:          fees,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(izumi.IzumiFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func NewLegacyIzumiProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, orderLens common.Address, fees []uint64) protocol.Factory {
	f := NewIzumiProtocolFactory(ctx, name, factory, orderLens, fees)
	f.(*IzumiProtocolFactory).legacy = true
	return f
}

func (f *IzumiProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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

func (f *IzumiProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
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

func (f *IzumiProtocolFactory) identifier(token0 token.Token, token1 token.Token, fee uint64) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(new(big.Int).SetUint64(fee), 3)).Hex()
	}
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(new(big.Int).SetUint64(fee), 3)).Hex()
}

func (f *IzumiProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, fee uint64, persist bool) *izumiProtocol {
	p := &izumiProtocol{
		token0: token0,
		token1: token1,
		fee:    fee,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.SupportExactOutput = true
	if f.legacy {
		p.Abi = legacyPoolAbi
	} else {
		p.Abi = poolAbi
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

	return p
}

func (f *IzumiProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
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
			calls = append(calls, c.Call("pool", token0.Address(), token1.Address(), new(big.Int).SetUint64(fee)))
		}
	}
	return calls
}

func (f *IzumiProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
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

func (f *IzumiProtocolFactory) processLog(s *izumiFees, log *types.Log, header *types.Header) (*izumiFees, error) {
	switch log.Topics[0] {
	case f.Abi.Events["NewPool"].ID:
		event := new(izumi.IzumiFactoryNewPool)
		if err := state.Unpack(event, "NewPool", f.Abi, log); err != nil {
			return nil, err
		}
		fee := event.Fee.Uint64()
		pair := fmt.Sprintf("%s%s%s%s%d", event.TokenX, constants.PairSep, event.TokenY, constants.PairSep, fee)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.MustLocate(event.TokenX)
			if err != nil {
				return nil, err
			}
			token1, err := tl.MustLocate(event.TokenY)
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
