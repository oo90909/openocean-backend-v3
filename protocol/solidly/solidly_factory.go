package solidly

import (
	"bytes"
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/solidly"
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
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	_ = iota
	variantCamelot
	VariantEqualizer
)

var (
	SolidlyFactoryAbi = abis.Get(solidly.SolidlyFactoryABI)
	SolidlyPoolAbi    = abis.Get(solidly.SolidlyPoolABI)
	FeeFactoryAbi     = abis.Get(solidly.FeeFactoryABI)
	FeePoolAbi        = abis.Get(solidly.FeePoolABI)

	CamelotFactoryAbi = abis.Get(solidly.CamelotFactoryABI)
	CamelotPoolAbi    = abis.Get(solidly.CamelotPoolABI)

	DefaultFeeNumerator          = constants.BigOne
	DefaultFeeDenominator        = big.NewInt(10000)
	DefaultCamelotFeeDenominator = big.NewInt(100000)
)

type Fee struct {
	FeeCalls   func(pool common.Address, stable bool) []*multicall.ContractCall
	Normalizer func(result []any, stable bool) ([]*big.Int, *big.Int)
}

type SolidlyLikeProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	fee           *Fee
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	variant       int
	disabled      set.Set[string]
}

func NewSolidlyLikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, fee *Fee, abi *abi.ABI) *SolidlyLikeProtocolFactory {
	f := &SolidlyLikeProtocolFactory{
		fee:           fee,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		disabled:      set.NewMapSet[string](),
	}
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func NewSolidlyLikeProtocolFactoryWithVariant(ctx protocol.Context, name name.ProtocolName, factory common.Address, fee *Fee, abi *abi.ABI, variant int) *SolidlyLikeProtocolFactory {
	f := &SolidlyLikeProtocolFactory{
		fee:           fee,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		variant:       variant,
		disabled:      set.NewMapSet[string](),
	}
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func NewCamelotLikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, abi *abi.ABI) *SolidlyLikeProtocolFactory {
	f := &SolidlyLikeProtocolFactory{
		fee:           &Fee{},
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		variant:       variantCamelot,
		disabled:      set.NewMapSet[string](),
	}
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *SolidlyLikeProtocolFactory) Disable(pools ...common.Address) *SolidlyLikeProtocolFactory {
	for _, pool := range pools {
		f.disabled.Add(pool.Hex())
	}
	return f
}

func (f *SolidlyLikeProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	ps := make([]protocol.Protocol, 0, 2)
	flags := []string{"0", "1"}
	if f.variant == variantCamelot {
		flags = []string{"0"}
	}
	for _, stable := range flags {
		pair := strings.Join([]string{token0.Address().Hex(), token1.Address().Hex(), stable}, constants.PairSep)
		if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
			continue
		}
		if p, err := f.protocols.Get(pair); err == nil {
			if p.Id() == "0x47ffFa06Eeeef596d46cF7d58C3856A751eA68eD" && stable == "0" {
				// TODO dirty data
				continue
			} else if !f.disabled.Has(p.Id()) {
				ps = append(ps, p)
			}
		} else if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token0", token0.Address()).
				Stringer("token1", token1.Address()).
				Bool("stable", stable == "1").
				Err(err).
				Msg("failed to get protocol")
		}
	}

	return ps
}

func (f *SolidlyLikeProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(parts[0]))
	token1, _ := tl.Locate(common.HexToAddress(parts[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	stable := parts[2] == "1"

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1, stable))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, stable, false), nil
}

func (f *SolidlyLikeProtocolFactory) identifier(token0 token.Token, token1 token.Token, stable bool) string {
	stableByte := byte(0)
	if stable {
		stableByte = byte(1)
	}
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes(), []byte{stableByte}).Hex()
	}
	data := bytes.Join([][]byte{token0.Address().Bytes(), token1.Address().Bytes(), {stableByte}}, nil)
	return crypto.Keccak256Hash(data).Hex()
}

func (f *SolidlyLikeProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, stable, persist bool) *solidlyLikeProtocol {
	p := &solidlyLikeProtocol{
		token0:  token0,
		token1:  token1,
		fee:     f.fee,
		stable:  stable,
		variant: f.variant,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	if f.variant == variantCamelot {
		p.Abi = CamelotPoolAbi
	} else {
		p.Abi = SolidlyPoolAbi
	}

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token0, token1, stable)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *SolidlyLikeProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case SolidlyFactoryAbi.Events["PairCreated"].ID:
		event := new(solidly.SolidlyFactoryPairCreated)
		if err := state.Unpack(event, "PairCreated", SolidlyFactoryAbi, log); err != nil {
			return nil, err
		}
		stable := "0"
		if event.Stable {
			stable = "1"
		}
		f.addProtocol(event.Pair, event.Token0, event.Token1, stable)
	case SolidlyFactoryAbi.Events["PairCreated0"].ID:
		event := new(solidly.SolidlyFactoryPairCreated0)
		if err := state.Unpack(event, "PairCreated0", SolidlyFactoryAbi, log); err != nil {
			return nil, err
		}
		stable := "0"
		if event.Stable {
			stable = "1"
		}
		f.addProtocol(event.Pair, event.Token0, event.Token1, stable)
	case CamelotFactoryAbi.Events["PairCreated"].ID:
		event := new(solidly.CamelotFactoryPairCreated)
		if err := state.Unpack(event, "PairCreated", CamelotFactoryAbi, log); err != nil {
			return nil, err
		}
		f.addProtocol(event.Pair, event.Token0, event.Token1, "0")
	}

	return nil, nil
}

func (f *SolidlyLikeProtocolFactory) addProtocol(address, t0, t1 common.Address, stable string) {
	pair := strings.Join([]string{t0.Hex(), t1.Hex(), stable}, constants.PairSep)
	go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
		defer f.nils.Remove(pair)

		tl := token.TokenLocatorOfChain(f.ChainId())
		token0, err := tl.MustLocate(t0)
		if err != nil {
			return nil, err
		}
		token1, err := tl.MustLocate(t1)
		if err != nil {
			return nil, err
		}
		p := f.createProtocol(address, token0, token1, stable == "1", true)
		return p, nil
	})
}

func (f *SolidlyLikeProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	calls := make([]*multicall.ContractCall, 0, 2)
	c := multicall.NewContract(f.Address, f.Abi)
	flags := []string{"0", "1"}
	if f.variant == variantCamelot {
		flags = []string{"0"}
	}
	for _, stable := range flags {
		pair := strings.Join([]string{token0.Address().Hex(), token1.Address().Hex(), stable}, constants.PairSep)
		if !f.protocols.Has(pair) && !f.nils.Has(pair) {
			if f.ProtocolName() == string(name.Aerodrome) || f.ProtocolName() == string(name.VelodromeV2) {
				calls = append(calls, c.Call("getPool", from.Address(), to.Address(), stable == "1"))
			} else if f.variant == variantCamelot {
				calls = append(calls, c.Call("getPair", from.Address(), to.Address()))
			} else {
				calls = append(calls, c.Call("getPair", from.Address(), to.Address(), stable == "1"))
			}
		}
	}
	return calls
}

func (f *SolidlyLikeProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == len(calls) {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}

		ps := make([]protocol.Protocol, 0, len(calls))
		for i, call := range calls {
			stable := "0"
			if len(call.Args()) > 2 && call.Args()[2].(bool) {
				stable = "1"
			}
			pair := strings.Join([]string{token0.Address().Hex(), token1.Address().Hex(), stable}, constants.PairSep)
			address, ok := results[i].(common.Address)
			// if not convertible, it means the rpc error occurred so try update the state next round
			if ok {
				if address == constants.ZeroAddress {
					f.nils.Add(pair)
				} else {
					p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
						return f.createProtocol(address, token0, token1, stable == "1", true), nil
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
