package sushi

import (
	"fmt"
	"math/big"
	goslices "slices"
	"strings"
	"sync"

	"backend.v3/abis"
	"backend.v3/abis/generated/sushi"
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

var (
	bentoAbi    = abis.Get(sushi.BentoBoxABI)
	deployerAbi = abis.Get(sushi.MasterDeployerABI)
)

type TridentProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	bento     common.Address
	stable    bool
	counts    sync.Map
	nils      set.Set[string]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewTridentProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, deployer, bento common.Address, stable bool) protocol.Factory {
	f := &TridentProtocolFactory{
		bento:  bento,
		stable: stable,
		nils:   set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.LogSubscriberConfig.Collaterals = []common.Address{deployer}
	f.EnsureBaseFactory(ctx, factory, name)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocols)
	f.Scale().OnNotification(f, func(value string) {
		parts := strings.Split(value, constants.PairSep)
		if len(parts) == 3 {
			go f.add(common.HexToAddress(parts[0]), common.HexToAddress(parts[1]), common.HexToAddress(parts[2]))
		}
	})
	return f
}

func (f *TridentProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	}
	if v, ok := f.counts.Load(pair); ok && v.(int) == 0 {
		return nil
	}

	ps, err := f.protocols.Get(pair)
	if err != nil {
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token0", token0.Address()).
				Stringer("token1", token1.Address()).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	return ps
}

func (f *TridentProtocolFactory) getProtocols(pair string) ([]protocol.Protocol, error) {
	tokens := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(tokens[0]))
	token1, _ := tl.Locate(common.HexToAddress(tokens[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.counts.LoadOrStore(pair, 0)
		return nil, cache.ErrCanNotLoadValue
	}

	ps := make([]protocol.Protocol, len(stored))
	for i, v := range stored {
		ps[i] = f.createProtocol(common.HexToAddress(v.Id), token0, token1, f.stable)
	}
	return ps, nil
}

func (f *TridentProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
	}
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes(), f.Address.Bytes()).Hex()
}

func (f *TridentProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, stable bool) protocol.Protocol {
	p := &tridentProtocol{
		token0: token0,
		token1: token1,
		stable: stable,
		bento:  f.bento,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.LogSubscriberConfig.Collaterals = []common.Address{f.bento}
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(sushi.TridentPoolABI)

	return p
}

func (f *TridentProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) {
		return nil
	}
	v, ok := f.counts.Load(pair)
	mc := multicall.NewContract(f.Address, abis.Get(sushi.TridentFactoryABI))
	if !ok {
		// phase 1/2 - get the onchain pools count
		return []*multicall.ContractCall{mc.Call("poolsCount", token0.Address(), token1.Address())}
	} else if count := v.(int); count == 0 {
		// phase 1/2 - get the onchain pools count
		return []*multicall.ContractCall{mc.Call("poolsCount", token0.Address(), token1.Address())}
	} else if count > 0 {
		if f.protocols.Has(pair) {
			current, _ := f.protocols.Get(pair)
			if len(current) == count {
				f.counts.Store(pair, -1)
				return nil
			}
		}
		// phase 2/2 - get pools
		return []*multicall.ContractCall{mc.Call("getPools", token0.Address(), token1.Address(), constants.BigZero, big.NewInt(int64(count)))}
	}
	return nil
}

func (f *TridentProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	call := calls[0]
	token0, token1 := from, to
	if token1.SortsBefore(token0) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if call.Method().RawName == "poolsCount" {
		if count, ok := results[0].(*big.Int); ok {
			if count.Cmp(constants.BigZero) == 0 {
				f.nils.Add(pair)
			} else {
				f.counts.Store(pair, int(count.Int64()))
			}
		}
	} else if call.Method().RawName == "getPools" {
		if pools, ok := results[0].([]common.Address); ok {
			ids := make([]string, 0, len(pools))
			ps, _ := f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
				if len(current) == 0 {
					current = make([]protocol.Protocol, 0, len(pools))
				}
				for _, pool := range pools {
					if !goslices.ContainsFunc(current, func(p protocol.Protocol) bool { return p.Address() == pool }) {
						current = append(current, f.createProtocol(pool, token0, token1, f.stable))
					}
					ids = append(ids, pool.Hex())
				}
				return current, nil
			})
			go func() {
				s := storage.StorageOfChain(f.ChainId())
				identifier := f.identifier(token0, token1)
				if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: ids}); err != nil {
					f.Logger.Error().Strs("addrs", ids).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
				}
			}()
			f.counts.Store(pair, -1)
			return ps
		}
	}
	return nil
}

func (f *TridentProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == deployerAbi.Events["DeployPool"].ID {
		event := new(sushi.MasterDeployerDeployPool)
		if err := state.Unpack(event, "DeployPool", deployerAbi, log); err != nil {
			return nil, err
		}
		if event.Factory == f.Address {
			args := abi.Arguments{
				abi.Argument{Type: abis.AddressType},
				abi.Argument{Type: abis.AddressType},
			}
			values, err := args.Unpack(event.DeployData)
			if err != nil {
				return nil, err
			}

			t0 := values[0].(common.Address)
			t1 := values[1].(common.Address)
			if t1.Cmp(t0) < 0 {
				t0, t1 = t1, t0
			}
			go f.add(t0, t1, event.Pool)
		}
	}

	return nil, nil
}

func (f *TridentProtocolFactory) add(t0, t1, pool common.Address) error {
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, err := tl.MustLocate(t0)
	if err != nil {
		return err
	}
	token1, err := tl.MustLocate(t1)
	if err != nil {
		return err
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	ps, _ := f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
		if !goslices.ContainsFunc(current, func(p protocol.Protocol) bool { return p.Address() == pool }) {
			current = append(current, f.createProtocol(pool, token0, token1, f.stable))
			go f.Scale().Notify(f, fmt.Sprintf("%s%s%s", pair, constants.PairSep, pool))
		}
		return current, nil
	})
	f.nils.Remove(pair)

	if config.Master() {
		ids := make([]string, len(ps))
		for i, p := range ps {
			ids[i] = p.Id()
		}
		s := storage.StorageOfChain(f.ChainId())
		identifier := f.identifier(token0, token1)
		return s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: ids})
	}
	return nil
}
