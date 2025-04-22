package ambient

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/croc"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type poolIndices struct {
	Indices []*big.Int `json:"idx"`
}

type AmbientProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[poolIndices]

	dex           common.Address
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	protocolsSet  set.Set[protocol.Protocol]
}

func NewAmbientProtocolFactory(ctx protocol.Context, name name.ProtocolName, dex, query common.Address) protocol.Factory {
	f := &AmbientProtocolFactory{
		dex:           dex,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		protocolsSet:  set.NewSyncMapSet[protocol.Protocol](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{dex}, nil)
	f.EnsureBaseFactory(ctx, query, name)
	f.Abi = abis.Get(croc.CrocQueryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	f.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(time.Minute)
	f.BeforeInvalidate = func() bool {
		f.protocolsSet.Range(func(p protocol.Protocol) bool {
			p.(*ambientProtocol).Invalidate()
			return true
		})
		return false
	}
	return f
}

func (f *AmbientProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.refreshPoolIndices()
}

func (f *AmbientProtocolFactory) refreshPoolIndices() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(10 * time.Second)
				f.refreshPoolIndices()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.refreshPoolIndices()
			}()
		}
	}()

	key := fmt.Sprintf("croc:%d:%s", f.ChainId(), f.ProtocolName())
	state := f.StaleState()
	if len(state.Indices) == 0 || !config.Master() {
		state = new(poolIndices)
		if value, _ := rdb.Get(key); value != "" {
			if err = json.Unmarshal([]byte(value), state); err == nil && len(state.Indices) > 0 {
				f.SetState(state, f.StateBlockNumber()) // set the cached indices
			}
		}
	}
	if !config.Master() {
		return
	}

	m := multicall.MulticallOfChain(f.ChainId())
	c := multicall.NewContract(f.Address, f.Abi)
	calls := make([]*multicall.ContractCall, 1000)
	for i := 0; i < 1000; i++ {
		calls[i] = c.Call("queryPoolTemplate", big.NewInt(int64(i)))
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}

	indices := make([]*big.Int, 0)
	for i, raw := range raws {
		var pool croc.PoolSpecsPool
		abi.ConvertType(raw, &pool)
		if pool.Schema > 0 {
			indices = append(indices, big.NewInt(int64(i)))
		}
	}

	state = &poolIndices{Indices: indices}
	f.SetState(state, f.StateBlockNumber())
	if value, err := json.Marshal(state); err == nil {
		rdb.Set(key, value)
	}
	return
}

func (f *AmbientProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) || from.Equals(to.Wrapped()) || to.Equals(from.Wrapped()) {
		return nil
	}
	token0, token1 := ambientToken(from), ambientToken(to)
	if token0.Cmp(token1) > 0 {
		token0, token1 = token1, token0
	}

	state := f.StaleState()
	if state == nil {
		return nil
	}
	indices := state.Indices
	ps := make([]protocol.Protocol, 0, len(indices))
	for _, index := range indices {
		pair := fmt.Sprintf("%s%s%s%s%d", token0, constants.PairSep, token1, constants.PairSep, index.Uint64())
		if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
			continue
		}
		if p, err := f.protocols.Get(pair); err == nil {
			ps = append(ps, p)
		} else if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token0", token0).
				Stringer("token1", token1).
				Stringer("index", index).
				Err(err).
				Msg("failed to get protocol")
		}
	}

	return ps
}

func (f *AmbientProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(parts[0]))
	token1, _ := tl.Locate(common.HexToAddress(parts[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	index, _ := new(big.Int).SetString(parts[2], 0)

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1, index))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddress.Hex()
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(token0, token1, index, false), nil
}

func (f *AmbientProtocolFactory) identifier(base token.Token, quote token.Token, index *big.Int) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), ambientToken(base).Bytes(), ambientToken(quote).Bytes(), index.Bytes()).Hex()
}

func (f *AmbientProtocolFactory) createProtocol(base, quote token.Token, index *big.Int, persist bool) protocol.Protocol {
	p := &ambientProtocol{
		base:  base,
		quote: quote,
		index: index,
	}
	p.hash = crypto.Keccak256Hash(abis.Encode(
		[]abi.Type{abis.AddressType, abis.AddressType, abis.Uint256Type},
		ambientToken(p.base), ambientToken(p.quote), p.index,
	))
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.dex}, nil)
	p.EnsureBaseProtocolWithId(f, f.dex, fmt.Sprintf("%s-%s-%s-%d", f.ProtocolName(), ambientToken(base), ambientToken(quote), index.Uint64()))
	p.SkipSubscribe()
	p.Abi = f.Abi
	f.protocolsSet.Add(p)

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(base, quote, index)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{f.dex.Hex()}}); err != nil {
				f.Logger.Error().Stringer("addr", f.dex).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *AmbientProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := ambientToken(from), ambientToken(to)
	if token0.Cmp(token1) > 0 {
		token0, token1 = token1, token0
	}

	state := f.StaleState()
	if state == nil {
		return nil
	}
	indices := state.Indices
	calls := make([]*multicall.ContractCall, 0, len(indices))
	c := multicall.NewContract(f.Address, f.Abi)
	for _, index := range indices {
		pair := fmt.Sprintf("%s%s%s%s%d", token0, constants.PairSep, token1, constants.PairSep, index.Uint64())
		if !f.protocols.Has(pair) && !f.nils.Has(pair) {
			calls = append(calls, c.Call("queryPoolParams", token0, token1, index))
		}
	}
	return calls
}

func (f *AmbientProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == len(calls) {
		token0, token1 := ambientToken(from), ambientToken(to)
		if token0.Cmp(token1) > 0 {
			token0, token1 = token1, token0
			from, to = to, from
		}

		ps := make([]protocol.Protocol, 0, len(calls))
		for i, call := range calls {
			index := call.Args()[2].(*big.Int)
			pair := fmt.Sprintf("%s%s%s%s%d", token0, constants.PairSep, token1, constants.PairSep, index.Uint64())

			var pool croc.PoolSpecsPool
			abi.ConvertType(results[i], &pool)
			if pool.Schema == 0 {
				f.nils.Add(pair)
			} else {
				p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(from, to, index, true), nil
				})
				ps = append(ps, p)
			}
			f.nilsInStorage.Remove(pair)
		}
		return ps
	}
	return nil
}

func ambientToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}
