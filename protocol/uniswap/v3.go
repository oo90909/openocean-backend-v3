package uniswap

import (
	"fmt"
	"math/big"
	goslices "slices"
	"strconv"
	"strings"
	"sync/atomic"

	"backend.v3/abis"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/pkg/slices"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/protocol/uniswap/entities"
	"backend.v3/protocol/uniswap/variant"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	UniswapV3FactoryAbi        = abis.Get(uniswap.UniswapV3FactoryABI)
	UniswapV3PoolAbi           = abis.Get(uniswap.UniswapV3PoolABI)
	PancakeV3StateMulticallAbi = abis.Get(uniswap.PancakeV3StateMulticallABI)
)

var (
	LowestFee uint64 = 100
	LowFee    uint64 = 500
	MediumFee uint64 = 3000
	HighFee   uint64 = 10000
)

var (
	DefaultV3Fees        = []uint64{LowestFee, LowFee, MediumFee, HighFee}
	DefaultPancakeV3Fees = []uint64{LowestFee, LowFee, 2500, HighFee}
)

type V3Config struct {
	Variant             variant.UniswapV3Variant
	StateMulticall      common.Address
	StateMulticallAbi   *abi.ABI
	StatePoolNormalizer func(result any) *entities.PoolState
}

type pivot struct {
	Observation struct {
		BlockTimestamp                    uint32
		TickCumulative                    *big.Int
		SecondsPerLiquidityCumulativeX128 *big.Int
		Initialized                       bool `json:"initialized"`
	}
	TickBitmap entities.TickBitmap
	Ticks      entities.Ticks
}

var (
	UniswapV3StatePoolNormalizer = func(result any) *entities.PoolState {
		pool := new(uniswap.IUniswapV3StateMulticallStateResult)
		pool = abi.ConvertType(result, pool).(*uniswap.IUniswapV3StateMulticallStateResult)

		p := new(pivot)
		p = abi.ConvertType(struct {
			Observation uniswap.IUniswapV3StateMulticallObservation
			TickBitmap  []uniswap.IUniswapV3StateMulticallTickBitMapMappings
			Ticks       []uniswap.IUniswapV3StateMulticallTickInfoMappings
		}{
			Observation: pool.Observation,
			TickBitmap:  pool.TickBitmap,
			Ticks:       pool.Ticks,
		}, p).(*pivot)

		state := &entities.PoolState{
			Liquidity:   pool.Liquidity,
			TickSpacing: pool.TickSpacing,
			TickBitmap:  p.TickBitmap,
			Ticks:       p.Ticks,
		}
		state.Slot0.SqrtPriceX96 = pool.Slot0.SqrtPriceX96
		state.Slot0.Tick = pool.Slot0.Tick

		return state
	}

	PancakeV3StatePoolNormalizer = func(result any) *entities.PoolState {
		pool := new(uniswap.IPancakeV3StateMulticallStateResult)
		pool = abi.ConvertType(result, pool).(*uniswap.IPancakeV3StateMulticallStateResult)

		p := new(pivot)
		p = abi.ConvertType(struct {
			Observation uniswap.IPancakeV3StateMulticallObservation
			TickBitmap  []uniswap.IPancakeV3StateMulticallTickBitMapMappings
			Ticks       []uniswap.IPancakeV3StateMulticallTickInfoMappings
		}{
			Observation: pool.Observation,
			TickBitmap:  pool.TickBitmap,
			Ticks:       pool.Ticks,
		}, p).(*pivot)

		state := &entities.PoolState{
			Liquidity:   pool.Liquidity,
			TickSpacing: pool.TickSpacing,
			TickBitmap:  p.TickBitmap,
			Ticks:       p.Ticks,
		}
		state.Slot0.SqrtPriceX96 = pool.Slot0.SqrtPriceX96
		state.Slot0.Tick = pool.Slot0.Tick

		return state
	}
)

type uniswapV3Fees struct {
	fees []uint64
}

type UniswapV3ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	fees          atomic.Pointer[uniswapV3Fees]
	nils          set.Set[string]
	nilsInStorage set.Set[string]
	protocols     *cache.LoadableSimpleCache[string, protocol.Protocol]
	config        V3Config
}

func NewUniswapV3ProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory common.Address, fees []uint64, abi *abi.ABI, config V3Config) protocol.Factory {
	f := &UniswapV3ProtocolFactory{
		nils:          set.NewSyncMapSet[string](),
		nilsInStorage: set.NewSyncMapSet[string](),
		config:        config,
	}
	f.fees.Store(&uniswapV3Fees{fees})
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = abi
	f.protocols = cache.NewLoadableSimpleCache[string, protocol.Protocol](f.getProtocol)
	return f
}

func (f *UniswapV3ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	fees := f.fees.Load().fees
	ps := make([]protocol.Protocol, 0, len(fees))
	for _, fee := range fees {
		pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, fee)
		if f.nils.Has(pair) || f.nilsInStorage.Has(pair) {
			continue
		}
		if p, err := f.protocols.Get(pair); err == nil {
			ps = append(ps, p)
		}
		// TODO logging error
	}

	return ps
}

func (f *UniswapV3ProtocolFactory) getProtocol(pair string) (protocol.Protocol, error) {
	parts := strings.Split(pair, constants.PairSep)
	tl := token.TokenLocatorOfChain(f.ChainId())
	token0, _ := tl.Locate(common.HexToAddress(parts[0]))
	token1, _ := tl.Locate(common.HexToAddress(parts[1]))
	if token0 == nil || token1 == nil {
		return nil, cache.ErrCanNotLoadValue
	}
	fee, _ := strconv.Atoi(parts[2])

	s := storage.ServiceStorageOfChain(f.ChainId())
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

func (f *UniswapV3ProtocolFactory) identifier(token0 token.Token, token1 token.Token, fee uint64) string {
	return crypto.Keccak256Hash(token0.Address().Bytes(), token1.Address().Bytes(), math.PaddedBigBytes(new(big.Int).SetUint64(fee), 3)).Hex()
}

func (f *UniswapV3ProtocolFactory) createProtocol(address common.Address, token0 token.Token, token1 token.Token, fee uint64, persist bool) *uniswapV3Protocol {
	p := &uniswapV3Protocol{
		token0: token0,
		token1: token1,
		fee:    fee,
		config: &f.config,
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Flgs.Sendable = true
	p.Flgs.SupportExactOutput = true // TODO solidilyV3
	p.Abi = abis.Get(uniswap.UniswapV3PoolABI)

	if persist {
		go func() {
			s := storage.ServiceStorageOfChain(f.ChainId())
			s.PersistProtocols(f.ProtocolName(), f.identifier(token0, token1, fee), &storage.LoadedProtocols{Ids: []string{p.Id()}}) // TODO logging error
		}()
	}

	return p
}

func (f *UniswapV3ProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	if log.Topics[0] == f.Abi.Events["FeeAmountEnabled"].ID {
		event := new(uniswap.UniswapV3FactoryFeeAmountEnabled)
		if err := state.Unpack(event, "FeeAmountEnabled", f.Abi, log); err != nil {
			return nil, err
		}
		fee := event.Fee.Uint64()
		f.addFee(fee)
	}

	if log.Topics[0] == f.Abi.Events["PoolCreated"].ID {
		event := new(uniswap.UniswapV3FactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", f.Abi, log); err != nil {
			return nil, err
		}

		fee := event.Fee.Uint64()
		pair := fmt.Sprintf("%s%s%s%s%d", event.Token0, constants.PairSep, event.Token1, constants.PairSep, fee)
		go f.protocols.GetOrLoad(pair, func(_ string) (protocol.Protocol, error) {
			defer f.addFee(fee)
			defer f.nils.Remove(pair)

			tl := token.TokenLocatorOfChain(f.ChainId())
			token0, err := tl.Locate(event.Token0)
			if err != nil {
				return nil, err
			}
			token1, err := tl.Locate(event.Token1)
			if err != nil {
				return nil, err
			}
			p := f.createProtocol(event.Pool, token0, token1, fee, true)
			return p, nil
		})
	}

	return nil, nil
}

func (f *UniswapV3ProtocolFactory) addFee(fee uint64) {
	fees := f.fees.Load().fees
	if !goslices.Contains(fees, fee) {
		fees = append(fees, fee)
		f.fees.Store(&uniswapV3Fees{fees})
	}
}

func (f *UniswapV3ProtocolFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Native() || to.Native() || from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}

	fees := f.fees.Load().fees
	calls := make([]*multicall.ContractCall, 0, len(fees))
	c := multicall.NewContract(f.Address, f.Abi)
	for _, fee := range fees {
		pair := fmt.Sprintf("%s%s%s%s%d", token0.Address(), constants.PairSep, token1.Address(), constants.PairSep, fee)
		if !f.protocols.Has(pair) && !f.nils.Has(pair) {
			calls = append(calls, c.Call("getPool", token0.Address(), token1.Address(), new(big.Int).SetUint64(fee)))
		}
	}
	return calls
}

func (f *UniswapV3ProtocolFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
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

type uniswapV3Protocol struct {
	protocol.BaseStatefulProtocol[uniswapV3State]

	token0 token.Token
	token1 token.Token
	fee    uint64
	config *V3Config
}

func (p *uniswapV3Protocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	normalizer := p.config.StatePoolNormalizer
	if normalizer == nil {
		normalizer = UniswapV3StatePoolNormalizer
	}
	return &uniswapV3State{
		Pool:     normalizer(rawArray[0]).Ensure(p.bitmapQueryRange()),
		Balance0: rawArray[1].(*big.Int),
		Balance1: rawArray[2].(*big.Int),
	}
}

func (p *uniswapV3Protocol) Calls() []*multicall.ContractCall {
	abi := p.config.StateMulticallAbi
	if abi == nil {
		abi = abis.Get(uniswap.V3StateMulticallABI)
	}
	mc := multicall.NewContract(p.config.StateMulticall, abi)
	return []*multicall.ContractCall{
		mc.Call(
			"getFullStateWithRelativeBitmaps",
			p.Factory().(*UniswapV3ProtocolFactory).Address,
			p.token0.Address(),
			p.token1.Address(),
			new(big.Int).SetUint64(p.fee),
			p.bitmapQueryRange(),
			p.bitmapQueryRange(),
		),
		multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *uniswapV3Protocol) bitmapQueryRange() int16 {
	if p.fee <= 100 {
		return 20 // TODO smallest fee/tickSpacing
	} else if p.fee <= 500 {
		return 20
	}
	return 12 // should be adequate for large tickSpacing
}

func (p *uniswapV3Protocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV3Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000) // TODO
	pool := state.Pool.NewPool(p.token0, p.token1, p.fee)
	var targetBalance *big.Int
	if from.SortsBefore(to) {
		targetBalance = state.Balance1
	} else {
		targetBalance = state.Balance0
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, err := pool.GetOutputAmount(from, input, nil)
		if err != nil {
			return nil, nil, err
		}
		if output.Cmp(targetBalance) >= 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *uniswapV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, _ := b.SingleAndDirectRoute()
	amount := constants.BigOne
	exactOuput := args.NextRequireExactInput()
	if exactOuput {
		amount = new(big.Int).Neg(args.Output)
	} else if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}

	call, bias := b.UniswapV3Call(p.Address(), from, to, p.fee, amount, receiver, int(p.config.Variant))
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}

func (p *uniswapV3Protocol) Identifier() string {
	return p.Factory().(*UniswapV3ProtocolFactory).identifier(p.token0, p.token1, p.fee)
}

func (p *uniswapV3Protocol) processLog(s *uniswapV3State, log *types.Log, header *types.Header) (*uniswapV3State, error) {
	if log.Topics[0] == p.Abi.Events["Mint"].ID {
		event := new(uniswap.UniswapV3PoolMint)
		if err := state.Unpack(event, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMint(event)
	}

	if log.Topics[0] == p.Abi.Events["Burn"].ID {
		event := new(uniswap.UniswapV3PoolBurn)
		if err := state.Unpack(event, "Burn", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onBurn(event)
	}

	if log.Topics[0] == p.Abi.Events["Flash"].ID {
		event := new(uniswap.UniswapV3PoolFlash)
		if err := state.Unpack(event, "Flash", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onFlash(event)
	}

	if log.Topics[0] == p.Abi.Events["Collect"].ID {
		event := new(uniswap.UniswapV3PoolCollect)
		if err := state.Unpack(event, "Collect", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollect(event)
	}

	if log.Topics[0] == p.Abi.Events["CollectProtocol"].ID {
		event := new(uniswap.UniswapV3PoolCollectProtocol)
		if err := state.Unpack(event, "CollectProtocol", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onCollectProtocol(event)
	}

	if log.Topics[0] == p.Abi.Events["Swap"].ID {
		event := new(uniswap.UniswapV3PoolSwap)
		if err := state.Unpack(event, "Swap", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onSwap(event)
	}

	return nil, nil
}
