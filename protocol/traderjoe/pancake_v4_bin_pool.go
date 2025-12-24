package traderjoe

import (
	"bytes"
	"math/big"
	"slices"
	"strconv"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/traderjoe"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/protocol/uniswap"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

type BinGraphPool struct {
	Id         graphql.String
	Hooks      graphql.String
	BaseFeePct graphql.String
	TokenX     struct {
		Id graphql.String
	}
	TokenY struct {
		Id graphql.String
	}
	Parameters graphql.String // used by pancakeV4Cl pools
	Block      graphql.String
}

func (p *BinGraphPool) PoolKey() (key traderjoe.PoolKey) {
	key.Currency0 = common.HexToAddress(string(p.TokenX.Id))
	key.Currency1 = common.HexToAddress(string(p.TokenY.Id))
	key.Hooks = common.HexToAddress(string(p.Hooks))

	// the fee is in float format
	fee, _ := strconv.ParseFloat(string(p.BaseFeePct), 64)
	key.Fee = big.NewInt(int64(fee * 10000))

	key.Parameters = common.HexToHash(string(p.Parameters))
	return
}

type PathKey = uniswap.CLPathKey

var (
	ExactInputParams = uniswap.CLExactInputParams
	SwapExactIn      = byte(0x1d)
)

type pancakeV4BinProtocol struct {
	protocol.BaseStatefulProtocol[pancakeV4BinState]

	poolId     common.Hash
	token0     token.Token
	token1     token.Token
	hooks      common.Address
	fee        *big.Int
	binStep    uint64
	parameters [32]byte

	bins rfq.OffchainState[traderJoeBins]
}

func (p *pancakeV4BinProtocol) NormalizeState(raw any, blockNumber uint64) any {
	slot0 := raw.([]any)[0].([]any)
	state := &pancakeV4BinState{
		BinStep:      p.binStep,
		ActiveId:     slot0[0].(*big.Int),
		ProtocolFees: uniswap.ProtocolFees(slot0[1].(*big.Int)),
		LpFee:        slot0[2].(*big.Int),
		Bins:         &p.bins,
	}
	return state
}

func (p *pancakeV4BinProtocol) Calls() []*multicall.ContractCall {
	go p.loadBins()
	mc := multicall.NewContract(p.Factory().(*PancakeV4BinProtocolFactory).Address, p.Abi)
	return []*multicall.ContractCall{mc.Call("getSlot0", p.poolId)}
}

func (p *pancakeV4BinProtocol) setBins(bins *traderJoeBins) {
	p.bins.Set(bins)
	if state := p.StaleState(); state != nil {
		p.UpdateStateInRedis(state)
	}
}

func (p *pancakeV4BinProtocol) loadBins() (err error) {
	if r := recover(); r != nil || err != nil {
		if r != nil {
			p.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
		} else if err != nil {
			p.Logger.Error().Stringer("id", p.poolId).Err(err).Msg("failed to load bins")
			p.Invalidate() // TODO retry
		}
	}

	m := multicall.MulticallOfChain(p.ChainId())
	lens := multicall.NewContract(p.Factory().(*PancakeV4BinProtocolFactory).lens, abis.Get(traderjoe.IPoolIdBinLensABI))
	calls := []*multicall.ContractCall{lens.Call("getNonEmptyBinIds", p.poolId)}

	ctx, cancel := config.RpcContext()
	defer cancel()
	bn, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	binIds := raws[0].([]*big.Int)
	slices.SortStableFunc(binIds, func(a, b *big.Int) int { return a.Cmp(b) })

	calls = make([]*multicall.ContractCall, len(binIds))
	callCounts := make([]int, len(binIds))
	consumers := make([]*traderjoe.PopulatedBin, len(binIds))
	for i, binId := range binIds {
		calls[i] = lens.Call("getBin", p.poolId, binId)
		callCounts[i] = 1
		consumers[i] = new(traderjoe.PopulatedBin)
	}
	state.Fetch(m, consumers, callCounts, calls, 0, func(bin *traderjoe.PopulatedBin, raw any, _ uint64) {
		abi.ConvertType(raw.([]any)[0], bin) // will panic if raw is nil
	}, bn)

	bins := make([]traderJoeBin, 0)
	for _, v := range consumers {
		if v.BinId == nil {
			err = errors.New("rpc failed")
			return
		}
		bins = append(bins, traderJoeBin{
			Id:       v.BinId,
			ReserveX: v.ReserveX,
			ReserveY: v.ReserveY,
		})
	}

	p.setBins(asTraderJoeBins(bins))
	return
}

func (p *pancakeV4BinProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *pancakeV4BinProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.ActiveId.Sign() == 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)
	token0, token1 := pancakeV4Token(from), pancakeV4Token(to)
	swapForY := token0.Cmp(token1) < 0

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := state.compute(swapForY, input)
		return output, gas, nil
	}
}

func (p *pancakeV4BinProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	f := p.Factory().(*PancakeV4BinProtocolFactory)
	var path *pancakeV4BinPath
	if v, ok := args.PrevValues()["pancakeV4BinPath"]; ok {
		path = v.(*pancakeV4BinPath)
		path.path = append(path.path, PathKey{
			IntermediateCurrency: pancakeV4Token(to),
			Fee:                  p.fee,
			Hooks:                p.hooks,
			PoolManager:          f.Address,
			HookData:             []byte{},
			Parameters:           p.parameters,
		})
	} else {
		path = &pancakeV4BinPath{
			from:         from,
			amount:       amount,
			distribution: b.Distribution(),
			path: []PathKey{{
				IntermediateCurrency: pancakeV4Token(to),
				Fee:                  p.fee,
				Hooks:                p.hooks,
				PoolManager:          f.Address,
				HookData:             []byte{},
				Parameters:           p.parameters,
			}},
			firstInRoute: b.FirstInRoute,
		}
	}
	if len(args.Siblings) == 0 && len(args.Next) == 1 {
		if next, ok := args.Next[0].(*pancakeV4BinProtocol); ok && next.Factory() == p.Factory() {
			args.Values()["pancakeV4BinPath"] = path
			return
		}
	}
	receiver := p.Receiver(b, args)

	actions := []byte{SwapExactIn, uniswap.Settle, uniswap.Take}
	params := make([][]byte, 3)
	params[0], _ = ExactInputParams.Pack(
		pancakeV4Token(path.from),
		path.path,
		path.amount,
		constants.BigZero,
	)
	params[0] = bytes.Join([][]byte{uniswap.ExactInputParamsPrefix[:], params[0]}, nil)
	params[1], _ = uniswap.SettleParams.Pack(
		pancakeV4Token(path.from),
		constants.BigZero,
		true,
	)
	params[2], _ = uniswap.TakeParams.Pack(
		pancakeV4Token(to),
		receiver,
		constants.BigZero,
	)

	data, _ := uniswap.ActionsRouterParams.Pack(actions, params)
	data, _ = uniswap.UniversalRouterAbi.Pack("execute", []byte{0x10}, [][]byte{data})
	router := f.router

	if path.from.Native() {
		call := b.BuildCallWithTargetAndValue(data, router, path.amount)
		bias := big.NewInt(4 + 32*19)
		if path.firstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCallWith(path.from, call, bias, path.distribution)
		}
	} else {
		call := b.BuildCallWithTarget(data, router)
		bias := big.NewInt(4 + 32*19)
		approve, approveBias := b.Permit2ApproveCallsWith(path.from, router, path.amount, constants.PancakePermit2)
		if path.firstInRoute {
			b.Append(approve[0], approve[1], call)
		} else {
			b.MultiDistributionCallWith(path.from, []openocean.IOpenOceanCallerCallDescription{approve[0], approve[1], call}, []*big.Int{approveBias[0], approveBias[1], bias}, path.distribution)
		}
	}
}

func (p *pancakeV4BinProtocol) ProtocolFee(from, to token.Token) float64 {
	return float64(p.fee.Uint64())
}

func (p *pancakeV4BinProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		cast := state.(*pancakeV4BinState)
		if cast.Bins != nil {
			p.bins.Set(cast.Bins.Get())
		}
		cast.Bins = &p.bins
	}
	return state, blockNumber, err
}

func (p *pancakeV4BinProtocol) processLog(s *pancakeV4BinState, log *types.Log, header *types.Header) (*pancakeV4BinState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["ProtocolFeeUpdated"].ID:
		event := new(traderjoe.PancakeV4BinPoolManagerProtocolFeeUpdated)
		if err := state.Unpack(event, "ProtocolFeeUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &pancakeV4BinState{
			BinStep:      s.BinStep,
			ActiveId:     s.ActiveId,
			ProtocolFees: uniswap.ProtocolFees(event.ProtocolFee),
			LpFee:        s.LpFee,
			Bins:         s.Bins,
		}, nil

	case p.Abi.Events["Donate"].ID:
		event := new(traderjoe.PancakeV4BinPoolManagerDonate)
		if err := state.Unpack(event, "Donate", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onDonate(event.BinId, event.Amount0, event.Amount1)

	case p.Abi.Events["Mint"].ID:
		event := new(traderjoe.PancakeV4BinPoolManagerMint)
		if err := state.Unpack(event, "Mint", p.Abi, log); err != nil {
			return nil, err
		}
		amounts := make([]*big.Int, len(event.Amounts))
		for i, amount := range event.Amounts {
			amounts[i] = new(big.Int).SetBytes(amount[:])
		}
		return s.onMint(event.Ids, amounts, header)

	case p.Abi.Events["Burn"].ID:
		event := new(traderjoe.PancakeV4BinPoolManagerBurn)
		if err := state.Unpack(event, "Burn", p.Abi, log); err != nil {
			return nil, err
		}
		amounts := make([]*big.Int, len(event.Amounts))
		for i, amount := range event.Amounts {
			amounts[i] = new(big.Int).SetBytes(amount[:])
		}
		return s.onBurn(event.Ids, amounts)

	case p.Abi.Events["Swap"].ID:
		return nil, state.ErrInvalidLogReceived // TODO handle swap event
	}
	return nil, nil
}

type pancakeV4BinPath struct {
	from         token.Token
	amount       *big.Int
	distribution trade.CallDistribution
	path         []PathKey
	firstInRoute bool
}
