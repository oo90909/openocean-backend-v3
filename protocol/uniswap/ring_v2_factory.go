package uniswap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/ring"
	"backend.v3/abis/generated/uniswap"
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
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	fewFactoryAbi = abis.Get(ring.FewFactoryABI)
)
var fewWrappedTokenAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [],
        "name": "token",
        "outputs": [
            {
                "internalType": "address",
                "name": "",
                "type": "address"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

type fewWrappedTokens struct {
	WrappedTokens map[common.Address]common.Address `json:"wts"`
}

type RingV2ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[fewWrappedTokens]

	fee           *Fee
	router        common.Address
	fewFactory    common.Address
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewRingV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, router, fewFactory common.Address, fee *Fee) protocol.Factory {
	f := &RingV2ProtocolFactory{
		fee:           fee,
		router:        router,
		fewFactory:    fewFactory,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureBaseFactory(ctx, factory, name)
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{f.Address}, nil)
	f.Abi = abis.Get(uniswap.UniswapV2FactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *RingV2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.refreshFewWrappedTokens()
}

func (f *RingV2ProtocolFactory) refreshFewWrappedTokens() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(10 * time.Second)
				f.refreshFewWrappedTokens()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.refreshFewWrappedTokens()
			}()
		}
	}()

	key := fmt.Sprintf("croc:%d:%s", f.ChainId(), f.ProtocolName())
	state := f.StaleState()
	if len(state.WrappedTokens) == 0 || !config.Master() {
		state = new(fewWrappedTokens)
		if value, _ := rdb.Get(key); value != "" {
			if err = json.Unmarshal([]byte(value), state); err == nil && len(state.WrappedTokens) > 0 {
				f.SetState(state, f.StateBlockNumber()) // set the cached wrapped tokens
			}
		}
	}
	if !config.Master() {
		return
	}

	fewFactoryCaller, err := ring.NewFewFactoryCaller(f.fewFactory, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	length, err := fewFactoryCaller.AllWrappedTokensLength(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	fewFactory := multicall.NewContract(f.fewFactory, fewFactoryAbi)
	calls := make([]*multicall.ContractCall, length.Int64())
	for i := 0; i < int(length.Int64()); i++ {
		calls[i] = fewFactory.Call("allWrappedTokens", big.NewInt(int64(i)))
	}
	raws := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
	tokens := make([]common.Address, length.Int64())
	for i, raw := range raws {
		tokens[i] = raw.(common.Address)
	}

	for i := 0; i < int(length.Int64()); i++ {
		calls[i] = multicall.NewContract(tokens[i], &fewWrappedTokenAbi).Call("token")
	}
	raws = multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
	wrappedTokens := make(map[common.Address]common.Address)
	for i, raw := range raws {
		wrappedTokens[raw.(common.Address)] = tokens[i]
	}

	state = &fewWrappedTokens{WrappedTokens: wrappedTokens}
	f.SetState(state, f.StateBlockNumber())
	if value, err := json.Marshal(state); err == nil {
		rdb.Set(key, value)
	}
	return
}

func (f *RingV2ProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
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
	return []protocol.Protocol{p}
}

func (f *RingV2ProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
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
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	fwToken0 := f.toFwToken(token0)
	fwToken1 := f.toFwToken(token1)
	if fwToken0 == nil || fwToken1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, fwToken0, fwToken1, false), nil
}

func (f *RingV2ProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
	}
	data := bytes.Join([][]byte{token0.Address().Bytes(), token1.Address().Bytes()}, nil)
	return crypto.Keccak256Hash(data).Hex()
}

func (f *RingV2ProtocolFactory) createProtocol(address common.Address, token0, token1, fwToken0, fwToken1 token.Token, persist bool) *ringV2Protocol {
	p := &ringV2Protocol{router: f.router, fee: f.fee, token0: token0, token1: token1, fwToken0: fwToken0, fwToken1: fwToken1}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(uniswap.UniswapV2PoolABI)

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

func (f *RingV2ProtocolFactory) GetProtocolCalls(from, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.nils.Has(pair) || f.protocols.Has(pair) {
		return nil
	}

	fwToken0 := f.toFwToken(token0)
	fwToken1 := f.toFwToken(token1)
	if fwToken0 == nil || fwToken1 == nil {
		return nil
	}
	mc := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{mc.Call("getPair", fwToken0.Address(), fwToken1.Address())}
}

func (f *RingV2ProtocolFactory) AfterCalled(from, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token0, token1 := from, to
		if to.SortsBefore(from) {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
		address, ok := results[0].(common.Address)
		// if not convertible, it means the rpc error occurred so try update the state next round
		if ok {
			defer f.nilsInStorage.Remove(pair)
			if address == constants.ZeroAddress {
				f.nils.Add(pair)
				return nil
			} else {
				fwToken0 := f.toFwToken(token0)
				fwToken1 := f.toFwToken(token1)
				if fwToken0 == nil || fwToken1 == nil {
					return nil
				}
				p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(address, token0, token1, fwToken0, fwToken1, true), nil
				})
				return []protocol.Protocol{p}
			}
		}
	}
	return nil
}

func (f *RingV2ProtocolFactory) toFwToken(t token.Token) token.Token {
	tl := token.TokenLocatorOfChain(f.ChainId())
	state := f.StaleState()

	fwAddress, exists := state.WrappedTokens[t.Address()]
	if !exists {
		return nil
	}

	fwToken, err := tl.MustLocate(fwAddress)
	if err != nil {
		return nil
	}
	return fwToken
}
