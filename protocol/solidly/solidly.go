package solidly

import (
	"bytes"
	"math/big"
	"strings"

	"backend.v3/constants"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type FixFee struct {
	Numerator   uint64
	Denominator uint64
}

type Fee struct {
	Stable         FixFee
	Volatile       FixFee
	NumeratorCalls func(pool common.Address, stable bool) []*multicall.ContractCall
	Normalizer     func(result any, stable bool) []*big.Int
}

type Config struct {
}

type SolidlyLikeProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	fee       *Fee
	nils      set.Set[string]
	protocols *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewSolidlyLikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, fee *Fee, abi *abi.ABI) protocol.Factory {
	f := &SolidlyLikeProtocolFactory{
		fee:  fee,
		nils: set.NewSyncMapSet[string](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, f.processLog)
	f.EnsureBaseFactory(ctx, address, name)
	f.Abi = abi
	// f.protocols = cache.NewLoadableSimpleCache[string, protocol.Protocol](f.getProtocol)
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
	for _, stable := range []string{"0", "1"} {
		pair := strings.Join([]string{token0.Address().Hex(), token1.Address().Hex(), stable}, constants.PairSep)
		if f.nils.Has(pair) {
			return nil
		}
		if p, err := f.protocols.Get(pair); err == nil {
			ps = append(ps, p)
		}
		// TODO logging error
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

	s := storage.ServiceStorageOfChain(f.ChainId())
	stored, err := s.FetchProtocols(f.ProtocolName(), f.identifier(token0, token1, stable))
	if err != nil {
		return nil, err
	} else if len(stored) == 0 || stored[0].Id == constants.ZeroAddress.Hex() {
		return nil, cache.ErrCanNotLoadValue
	}

	return f.createProtocol(common.HexToAddress(stored[0].Id), token0, token1, stable, false), nil
}

func (f *SolidlyLikeProtocolFactory) identifier(token0 token.Token, token1 token.Token, stable bool) string {
	stableByte := byte(0)
	if stable {
		stableByte = byte(1)
	}
	data := bytes.Join([][]byte{token0.Address().Bytes(), token1.Address().Bytes(), []byte{stableByte}}, nil)
	return crypto.Keccak256Hash(data).Hex()
}

func (f *SolidlyLikeProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, stable, persist bool) *uniswapV2LikeProtocol {
	p := &uniswapV2LikeProtocol{
		token0: token0,
		token1: token1,
		fee:    f.fee,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	// p.Abi = abis.Get(uniswap.UniswapV2PoolABI)

	if persist {
		go func() {
			s := storage.ServiceStorageOfChain(f.ChainId())
			s.PersistProtocols(f.ProtocolName(), f.identifier(token0, token1, stable), &storage.LoadedProtocols{Ids: []string{p.Id()}}) // TODO logging error
		}()
	}

	return p
}

func (f *SolidlyLikeProtocolFactory) processLog(state *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	return nil, nil
}
