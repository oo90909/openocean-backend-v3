package uniswap

import (
	"fmt"
	"math/big"
	"strings"

	"backend.v3/abi/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type reserves struct {
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
}

type Fee struct {
	Numerator     uint64
	Denominator   uint64
	NumeratorCall func(common.Address) *multicall.ContractCall
}

type UniswapV2LikeProtocolFactory struct {
	protocol.BaseFactory

	fee       *Fee
	abi       *abi.ABI
	nils      set.Set[string]
	protocols *cache.LoadableSimpleCache[string, protocol.Protocol]
}

func NewUniswapV2LikeProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, fee *Fee, abi *abi.ABI) protocol.Factory {
	f := &UniswapV2LikeProtocolFactory{
		fee:  fee,
		abi:  abi,
		nils: set.NewSyncMapSet[string](),
	}
	f.EnsureBaseFactory(ctx, address, name)
	f.protocols = cache.NewLoadableSimpleCache[string, protocol.Protocol](f.getProtocol)
	return f
}

func (f *UniswapV2LikeProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	pair := fmt.Sprintf("%s%s%s", from.Address(), constants.PairSep, to.Address())
	if f.nils.Has(pair) {
		return nil
	}
	p, err := f.protocols.Get(pair)
	if err != nil {
		// TODO logging error
		return nil
	}
	return []protocol.Protocol{p}
}

func (f *UniswapV2LikeProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	factory, err := uniswap.NewUniswapV2FactoryCaller(f.Address, f.Context().RpcClient())
	if err != nil {
		return nil, err
	}

	tokens := strings.Split(pair, constants.PairSep)
	l := token.TokenLocatorOfChain(f.ChainId())
	token0, err := l.Locate(common.HexToAddress(tokens[0]))
	if err != nil {
		return nil, err
	}
	token1, err := l.Locate(common.HexToAddress(tokens[1]))
	if err != nil {
		return nil, err
	}
	address, err := factory.GetPair(&bind.CallOpts{}, token0.Address(), token1.Address())
	if err != nil {
		return nil, err
	} else if constants.ZeroAddress.Cmp(address) == 0 {
		f.nils.Add(pair)
		return nil, cache.ErrCanNotLoadValue
	}

	p := &uniswapV2LikeProtocol{
		token0: token0,
		token1: token1,
		fee:    f.fee,
	}
	p.EnsureBaseProtocol(f, address)
	p.F.Sendable = true
	p.F.Recievable = true
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)

	return p, nil
}

type uniswapV2LikeProtocol struct {
	protocol.BaseStatefulProtocol[reserves]

	token0 token.Token
	token1 token.Token
	fee    *Fee
}

/// implements state.MulticallStateAware

func (p *uniswapV2LikeProtocol) NormalizeState(raw any) any {
	return nil
}

func (p *uniswapV2LikeProtocol) Calls() []*multicall.ContractCall {
	return nil
}

func (p *uniswapV2LikeProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV2LikeProtocol) ComputeOutputs(from token.Token, to token.Token, inputs []*big.Int, blockNumber uint64) distribution.ComputationOutputs[protocol.Protocol] {
	return nil
}

func (p *uniswapV2LikeProtocol) processLog(state *reserves, log *types.Log, header *types.Header) (*reserves, error) {
	return nil, nil
}
