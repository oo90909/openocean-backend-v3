package uniswap

import (
	"fmt"
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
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
	"github.com/ethereum/go-ethereum/crypto"
)

type uniswapV2State struct {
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
	nils      set.Set[string] // TODO ttl?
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
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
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
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(tokens[0]))
	token1, _ := tl.Locate(common.HexToAddress(tokens[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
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
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.F.Sendable = true
	p.F.Recievable = true
	p.Abi = abis.Get(uniswap.UniswapV2PoolABI)

	return p, nil
}

func (f *UniswapV2LikeProtocolFactory) identifier(token0 token.Token, token1 token.Token) string {
	arg := abi.Argument{Type: abis.AddressType}
	args := abi.Arguments{arg, arg}
	data, _ := args.Pack(token0.Address(), token1.Address())

	args = abi.Arguments{abi.Argument{Type: abis.BytesType}}
	data, _ = args.Pack(data)

	return crypto.Keccak256Hash(data).Hex()
}

type uniswapV2LikeProtocol struct {
	protocol.BaseStatefulProtocol[uniswapV2State]

	token0 token.Token
	token1 token.Token
	fee    *Fee
}

/// implements state.MulticallStateAware

func (p *uniswapV2LikeProtocol) NormalizeState(raw any) any {
	result := raw.([]any)[0].([]any)
	return &uniswapV2State{Reserve0: result[0].(*big.Int), Reserve1: result[1].(*big.Int)}
}

func (p *uniswapV2LikeProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address, p.Abi)
	calls := []*multicall.ContractCall{mc.Call("getReserves")}
	if p.fee.NumeratorCall != nil {
		calls = append(calls, p.fee.NumeratorCall(p.Address))
	}
	return calls
}

func (p *uniswapV2LikeProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV2LikeProtocol) Compute(from token.Token, to token.Token, blockNumber uint64) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	inReserve, outReserve := state.Reserve0, state.Reserve1
	if from.Equals(p.token1) {
		inReserve, outReserve = outReserve, inReserve
	}
	fn := new(big.Int).SetUint64(p.fee.Numerator)
	fd := new(big.Int).SetUint64(p.fee.Denominator)
	gas := constants.BigZero // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))              // input * (fd - fn)
		numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
		denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
		output := new(big.Int)
		if denominator.Cmp(output) > 0 {
			output = output.Div(numerator, denominator)
		}
		return output, gas, nil
	}
}

func (p *uniswapV2LikeProtocol) Identifier() string {
	return p.Factory().(*UniswapV2LikeProtocolFactory).identifier(p.token0, p.token1)
}

func (p *uniswapV2LikeProtocol) processLog(state *uniswapV2State, log *types.Log, header *types.Header) (*uniswapV2State, error) {
	return nil, nil
}
