package something

import (
	"backend.v3/abis"
	"backend.v3/abis/generated/something"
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

type CurveProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	factory       common.Address
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, *curveProtocol]
}

func NewCurveProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address) protocol.Factory {
	f := &CurveProtocolFactory{
		factory:       factory,
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abis.Get(something.SomethingCurveFactoryABI)
	f.protocols = cache.NewLoadableSimpleCache(f.getProtocol)
	f.nils = f.Scale().NilSet(f, f.nils)
	return f
}

func (f *CurveProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (!from.Native() && !to.Native()) || from.Equals(to) {
		return nil
	}
	tokenAddress := to.Address()
	if to.Native() {
		tokenAddress = from.Address()
	}
	pair := tokenAddress.Hex()
	if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
	if err != nil {
		if err != cache.ErrCanNotLoadValue {
			f.Logger.Error().
				Stringer("token", tokenAddress).
				Err(err).
				Msg("failed to get protocol")
		}
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *CurveProtocolFactory) getProtocol(pair string) (*curveProtocol, error) {
	tl := token.TokenLocatorOfChain(f.ChainId())
	token, _ := tl.Locate(common.HexToAddress(pair))
	if token == nil {
		return nil, cache.ErrCanNotLoadValue
	}

	s := storage.StorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || slices.Every(stored, func(_ int, e *storage.StoredProtocol) bool {
		return e.Id == constants.ZeroAddressHex
	}) {
		f.nilsInStorage.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}
	return f.createProtocol(common.HexToAddress(stored[0].Id), token, false), nil
}

func (f *CurveProtocolFactory) createProtocol(address common.Address, token token.Token, persist bool) *curveProtocol {
	p := &curveProtocol{token: token}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.factory}, nil)
	p.EnsureBaseProtocol(f, token.Address())
	p.Abi = abis.Get(something.SomethingCurveFactoryABI)

	if persist {
		go func() {
			s := storage.StorageOfChain(f.ChainId())
			identifier := f.identifier(token)
			if err := s.PersistProtocols(f.ProtocolName(), identifier, &storage.LoadedProtocols{Ids: []string{p.Id()}}); err != nil {
				f.Logger.Error().Stringer("addr", address).Str("identifier", identifier).Err(err).Msg("failed to persist protocol")
			}
		}()
	}

	return p
}

func (f *CurveProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["SmthTokenFactory__CurveCompleted"].ID:
		event := new(something.SomethingCurveFactorySmthTokenFactoryCurveCompleted)
		if err := state.Unpack(event, "SmthTokenFactory__CurveCompleted", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		p, err := f.protocols.Get(pair)
		if err != nil {
			return nil, nil
		}
		if s := p.StaleState(); s != nil {
			p.StatefulLogSubscriber.SetState(&curveState{
				AssetConfig:       s.AssetConfig,
				IsCompleted:       true,
				LiquidityMigrated: s.LiquidityMigrated,
				RTokenReserves:    event.RReserveToken,
				VQuoteReserves:    event.VReserveQuote,
				VTokenReserves:    event.VReserveToken,
				RQuoteReserves:    event.RReserveQuote,
			}, p.Factory().Context().LatestBlockNumber())
		}
		return nil, nil
	case f.Abi.Events["SmthTokenFactory__Sell"].ID:
		event := new(something.SomethingCurveFactorySmthTokenFactorySell)
		if err := state.Unpack(event, "SmthTokenFactory__Sell", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		p, err := f.protocols.Get(pair)
		if err != nil {
			return nil, nil
		}
		if s := p.StaleState(); s != nil {
			p.StatefulLogSubscriber.SetState(&curveState{
				AssetConfig:       s.AssetConfig,
				IsCompleted:       s.IsCompleted,
				LiquidityMigrated: s.LiquidityMigrated,
				RTokenReserves:    event.RReserveToken,
				VQuoteReserves:    event.VReserveQuote,
				VTokenReserves:    event.VReserveToken,
				RQuoteReserves:    event.RReserveQuote,
			}, p.Factory().Context().LatestBlockNumber())
		}
		return nil, nil
	case f.Abi.Events["SmthTokenFactory__Buy"].ID:
		event := new(something.SomethingCurveFactorySmthTokenFactoryBuy)
		if err := state.Unpack(event, "SmthTokenFactory__Buy", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		p, err := f.protocols.Get(pair)
		if err != nil {
			return nil, nil
		}
		if s := p.StaleState(); s != nil {
			p.StatefulLogSubscriber.SetState(&curveState{
				AssetConfig:       s.AssetConfig,
				IsCompleted:       s.IsCompleted,
				LiquidityMigrated: s.LiquidityMigrated,
				RTokenReserves:    event.RReserveToken,
				VQuoteReserves:    event.VReserveQuote,
				VTokenReserves:    event.VReserveToken,
				RQuoteReserves:    event.RReserveQuote,
			}, p.Factory().Context().LatestBlockNumber())
		}
		return nil, nil
	case f.Abi.Events["SmthTokenFactory__TokenLaunch"].ID:
		event := new(something.SomethingCurveFactorySmthTokenFactoryTokenLaunch)
		if err := state.Unpack(event, "SmthTokenFactory__TokenLaunch", f.Abi, log); err != nil {
			return nil, err
		}
		pair := event.Token.Hex()
		go f.protocols.GetOrLoad(pair, func(_ string) (*curveProtocol, error) {
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token, err := tl.MustLocate(event.Token)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Token, token, true)
			return p, nil
		})
		return nil, nil
	default:
		return nil, nil
	}
}

func (f *CurveProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if (!from.Native() && !to.Native()) || from.Equals(to) {
		return nil
	}
	tokenAddress := to.Address()
	if to.Native() {
		tokenAddress = from.Address()
	}
	pair := tokenAddress.Hex()
	if f.protocols.Has(pair) || f.nils.Has(pair) {
		return nil
	}
	c := multicall.NewContract(f.factory, f.Abi)
	return []*multicall.ContractCall{
		c.Call("tokenInfo", tokenAddress),
	}
}

func (f *CurveProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		token := to
		if to.Native() {
			token = from
		}
		pair := token.Address().Hex()
		var tokenInfo something.ISmthTokenFactoryTokenInfo
		abi.ConvertType(results[0], &tokenInfo)
		if tokenInfo.TokenAddress != constants.ZeroAddress &&
			!tokenInfo.IsCompleted && !tokenInfo.LiquidityMigrated {
			defer f.nilsInStorage.Remove(pair)
			p, _ := f.protocols.GetOrLoad(pair, func(_ string) (*curveProtocol, error) {
				return f.createProtocol(token.Address(), token, true), nil
			})
			return []protocol.Protocol{p}
		} else {
			f.nils.Add(pair)
			return nil
		}
	}
	return nil
}

func (f *CurveProtocolFactory) identifier(token token.Token) string {
	return crypto.Keccak256Hash(f.Address.Bytes(), token.Address().Bytes()).Hex()
}
