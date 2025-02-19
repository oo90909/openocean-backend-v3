package uniswap

import (
	"bytes"
	"fmt"
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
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
	UniswapV2FactoryAbi = abis.Get(uniswap.UniswapV2FactoryABI)
	UniswapV2PoolAbi    = abis.Get(uniswap.UniswapV2PoolABI)
	FeeFactoryAbi       = abis.Get(uniswap.FeeFactoryABI)
	FeePoolAbi          = abis.Get(uniswap.FeePoolABI)
)

type Fee struct {
	Numerator           uint64
	Denominator         uint64
	NumeratorCall       func(pool common.Address) *multicall.ContractCall
	NumeratorCallTokens func(token0, token1 token.Token) *multicall.ContractCall
	Normalizer          func(fee any) *big.Int
}

type uniswapV2LikeProtocolBuilder func(f *UniswapV2LikeProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol

type UniswapV2LikeProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	fee           *Fee
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	builder       uniswapV2LikeProtocolBuilder
	disabled      set.Set[string]
}

func NewUniswapV2LikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, fee *Fee, abi *abi.ABI) *UniswapV2LikeProtocolFactory {
	f := &UniswapV2LikeProtocolFactory{
		fee:           fee,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		builder: func(f *UniswapV2LikeProtocolFactory, address common.Address, token0, token1 token.Token) protocol.Protocol {
			p := &uniswapV2LikeProtocol{
				token0: token0,
				token1: token1,
				fee:    f.fee,
			}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
			p.EnsureBaseProtocol(f, address)
			p.Flgs.Sendable = true
			p.Flgs.Recievable = true
			p.Abi = UniswapV2PoolAbi
			return p
		},
		disabled: set.NewMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *UniswapV2LikeProtocolFactory) Disable(pools ...common.Address) *UniswapV2LikeProtocolFactory {
	for _, pool := range pools {
		f.disabled.Add(pool.Hex())
	}
	return f
}

func (f *UniswapV2LikeProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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
	if f.disabled.Has(p.Id()) {
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *UniswapV2LikeProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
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

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, false), nil
}

func (f *UniswapV2LikeProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	if config.GrpcStorage() {
		return crypto.Keccak256Hash(f.Address.Bytes(), token0.Address().Bytes(), token1.Address().Bytes()).Hex()
	}
	data := bytes.Join([][]byte{token0.Address().Bytes(), token1.Address().Bytes()}, nil)
	return crypto.Keccak256Hash(data).Hex()
}

func (f *UniswapV2LikeProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, persist bool) protocol.Protocol {
	p := f.builder(f, address, token0, token1)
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

func (f *UniswapV2LikeProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["PairCreated"].ID {
		event := new(uniswap.UniswapV2FactoryPairCreated)
		if err := state.Unpack(event, "PairCreated", f.Abi, log); err != nil {
			return nil, err
		}

		token0, token1 := event.Token0, event.Token1
		if token1.Cmp(token0) < 0 {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0, constants.PairSep, token1)
		go f.protocols.Reload(pair, func(key string, current protocol.Protocol) (protocol.Protocol, error) {
			defer f.nils.Remove(pair)

			if current == nil {
				tl := token.TokenLocatorOfChain(f.ChainId())
				token0, err := tl.MustLocate(event.Token0)
				if err != nil {
					return nil, err
				}
				token1, err := tl.MustLocate(event.Token1)
				if err != nil {
					return nil, err
				}
				current = f.createProtocol(event.Pair, token0, token1, true)
				f.Logger.Debug().Stringer("tx", log.TxHash).Stringer("pair", event.Pair).Msg("pair created")
			}
			return current, nil
		})
	}

	return nil, nil
}

func (f *UniswapV2LikeProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("getPair", from.Address(), to.Address())}
}

func (f *UniswapV2LikeProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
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
				p, _ := f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
					return f.createProtocol(address, token0, token1, true), nil
				})
				return []protocol.Protocol{p}
			}
		}
	}
	return nil
}
