package gambit

import (
	"math/big"
	"slices"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/gambit"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
)

type gmxV2Protocol struct {
	protocol.BaseStatefulProtocol[gmxV2State]

	tokens          []token.Token
	virtualMarketId string
	offchain        rfq.OffchainState[tokenPrices]
}

func (p *gmxV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &gmxV2State{
		VirtualMarketId:          p.virtualMarketId,
		PositiveSwapFeeFactor:    raws[0].(*big.Int),
		NegativeSwapFeeFactor:    raws[1].(*big.Int),
		MaxUiFee:                 raws[2].(*big.Int),
		UiFeeFactor:              raws[3].(*big.Int),
		SwapImpactExponentFactor: raws[4].(*big.Int),
		PositiveSwapImpactFactor: raws[5].(*big.Int),
		NegativeSwapImpactFactor: raws[6].(*big.Int),
		MultiplierFactor:         raws[7].(*big.Int),
		SingleSwapGasLimit:       raws[8].(*big.Int),
		SwapOrderGasLimit:        raws[9].(*big.Int),
		GasFeeBaseAmount:         raws[10].(*big.Int),
		GasFeePerOracle:          raws[11].(*big.Int),
		PoolAmounts:              [](*big.Int){raws[12].(*big.Int), raws[13].(*big.Int)},
		SwapImpactPoolAmounts:    [](*big.Int){raws[14].(*big.Int), raws[15].(*big.Int)},
		MaxPoolAmounts:           [](*big.Int){raws[16].(*big.Int), raws[17].(*big.Int)},
		Offchain:                 &p.offchain, // refer to the pointer in the protocol
	}
	if len(raws) > 18 {
		s.VirtualInventoryForSwaps = []*big.Int{raws[18].(*big.Int), raws[19].(*big.Int)}
	}
	return s
}

func (p *gmxV2Protocol) Calls() []*multicall.ContractCall {
	if p.virtualMarketId == "" {
		return nil
	}
	store := multicall.NewContract(p.Factory().(*GmxV2ProtocolFactory).store, abis.Get(gambit.DataStoreABI))
	market := p.Address()
	virtualMarketId := common.HexToHash(p.virtualMarketId)
	calls := []*multicall.ContractCall{
		store.Call("getUint", swapFeeFactorKey(market, true)),
		store.Call("getUint", swapFeeFactorKey(market, false)),
		store.Call("getUint", maxUiFeeFactorHash),
		store.Call("getUint", uiFeeFactorKey(constants.ZeroAddress)), // TODO uiFeeReceiver
		store.Call("getUint", swapImpactExponentFactorKey(market)),
		store.Call("getUint", swapImpactFactorKey(market, true)),
		store.Call("getUint", swapImpactFactorKey(market, false)),
		store.Call("getUint", estimatedGasFeeMultiplierFactorHash),
		store.Call("getUint", singleSwapGasLimitHash),
		store.Call("getUint", swapOrderGasLimitHash),
		store.Call("getUint", estimatedGasFeeBaseAmountV21Hash),
		store.Call("getUint", estimatedGasFeePerOraclePriceHash),
		store.Call("getUint", poolAmountKey(market, p.tokenAddress(0))),
		store.Call("getUint", poolAmountKey(market, p.tokenAddress(1))),
		store.Call("getUint", swapImpactPoolAmountKey(market, p.tokenAddress(0))),
		store.Call("getUint", swapImpactPoolAmountKey(market, p.tokenAddress(1))),
		store.Call("getUint", maxPoolAmountKey(market, p.tokenAddress(0))),
		store.Call("getUint", maxPoolAmountKey(market, p.tokenAddress(1))),
	}
	if virtualMarketId != [32]byte{} {
		calls = append(calls,
			store.Call("getUint", virtualInventoryForSwapsKey(virtualMarketId, true)),
			store.Call("getUint", virtualInventoryForSwapsKey(virtualMarketId, false)),
		)
	}
	return calls
}

func (p *gmxV2Protocol) Supports(t token.Token) bool {
	return slices.ContainsFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) })
}

func (p *gmxV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if offchain := p.offchain.Get(); offchain == nil || time.Since(offchain.Timestamp) > rfq.StateDuration {
		return nil
	}
	tokens := p.tokens
	i := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := gasstation.GetOrDefault(p, 850_000)
	if args.PrevExclusiveGmxV2() {
		gas = constants.BigZero
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, input), gas, nil
	}
}

type gmxV2Path struct {
	from         token.Token
	amount       *big.Int
	path         []common.Address
	firstInRoute bool
}

func (p *gmxV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *gmxV2Path
	if v, ok := args.PrevValues()["gmxV2Path"]; ok {
		path = v.(*gmxV2Path)
		path.path = append(path.path, p.Address())
	} else {
		path = &gmxV2Path{
			from:         from,
			amount:       amount,
			path:         []common.Address{p.Address()},
			firstInRoute: b.FirstInRoute,
		}
	}
	if singleRoute, _ := b.SingleAndDirectRoute(); singleRoute && len(args.Siblings) == 0 && len(args.Next) == 1 {
		if _, ok := args.Next[0].(*gmxV2Protocol); ok {
			args.Values()["gmxV2Path"] = path
			return
		}
	}

	from = path.from
	amount = path.amount
	state := p.StaleState()
	b.GmxFee = state.executionFee(len(path.path), b.Request.GasPrice)

	value := new(big.Int).Set(b.GmxFee)
	initial := from.Address()
	if from.Native() {
		if path.firstInRoute {
			value = value.Add(value, amount)
		} else {
			value.Set(constants.BigOne) // dynamic
		}
		initial = from.Wrapped().Address()
	}

	vault := p.Factory().(*GmxV2ProtocolFactory).vault
	data, _ := p.Abi.Pack("sendWnt", vault, value)
	calls := [][](byte){data}

	if !from.Native() {
		data, _ = p.Abi.Pack("sendTokens", from.Address(), vault, amount)
		calls = append(calls, data)
	}

	receiver := b.Receiver()
	data, _ = p.Abi.Pack("createOrder",
		gambit.IBaseOrderUtilsCreateOrderParams{
			Addresses: gambit.IBaseOrderUtilsCreateOrderParamsAddresses{
				Receiver:               receiver,
				CancellationReceiver:   receiver,
				InitialCollateralToken: initial,
				SwapPath:               path.path,
			},
			Numbers: gambit.IBaseOrderUtilsCreateOrderParamsNumbers{
				SizeDeltaUsd:                 constants.BigZero,
				InitialCollateralDeltaAmount: constants.BigZero,
				TriggerPrice:                 constants.BigZero,
				AcceptablePrice:              constants.BigZero,
				ExecutionFee:                 b.GmxFee,
				CallbackGasLimit:             constants.BigZero,
				MinOutputAmount:              b.Request.MinOutput(args.Output),
				ValidFromTime:                constants.BigZero,
			},
			ShouldUnwrapNativeToken: to.Native(),
		},
	)
	calls = append(calls, data)
	data, _ = p.Abi.Pack("multicall", calls)

	call := b.BuildCallWithTargetAndValue(data, p.Factory().(*GmxV2ProtocolFactory).Address, value)
	var bias *big.Int
	if from.Native() {
		bias = big.NewInt(4*2 + 32*7)
	} else {
		bias = big.NewInt(4*2 + 32*12)
	}

	if from.Native() {
		if path.firstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(from, p.Factory().(*GmxV2ProtocolFactory).router, amount)
		if path.firstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
	b.SetRfqDeadline(uint64(time.Now().Add(30 * time.Second).Unix()))
}

func (p *gmxV2Protocol) setTickers(tickers []ticker) {
	prices := make([]tokenPrice, len(p.tokens))
	for i, t := range p.tokens {
		if t.Native() {
			t = t.Wrapped()
		}
		j := slices.IndexFunc(tickers, func(v ticker) bool { return v.Token == t.Address() })
		prices[i].Max, _ = new(big.Int).SetString(tickers[j].MaxPrice, 0)
		prices[i].Min, _ = new(big.Int).SetString(tickers[j].MinPrice, 0)
		prices[i].Mid = new(big.Int).Div(new(big.Int).Add(prices[i].Max, prices[i].Min), constants.BigTwo)
	}
	p.offchain.Set(&tokenPrices{
		Prices:    prices,
		Timestamp: time.Now(),
	})
	// update state into redis
	state := p.StaleState()
	if state != nil {
		p.UpdateStateInRedis(state)
	}
}

func (p *gmxV2Protocol) tokenAddress(idx int) common.Address {
	t := p.tokens[idx]
	if t.Native() {
		return t.Wrapped().Address()
	}
	return t.Address()
}

func (p *gmxV2Protocol) Preflight() bool {
	if p.virtualMarketId == "" {
		state := p.StaleState()
		if state != nil {
			p.virtualMarketId = state.VirtualMarketId
			return false
		}
	}
	return true
}

func (p *gmxV2Protocol) SetPreflight(raw any, blockNumber uint64) {
	p.virtualMarketId = common.Hash(raw.([]any)[0].([32]byte)).Hex()
}

func (p *gmxV2Protocol) PreflightCalls() []*multicall.ContractCall {
	store := multicall.NewContract(p.Factory().(*GmxV2ProtocolFactory).store, abis.Get(gambit.DataStoreABI))
	return []*multicall.ContractCall{store.Call("getBytes32", virtualMarketIdKey(p.Address()))}
}

func (p *gmxV2Protocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		cast := state.(*gmxV2State)
		p.offchain.Set(cast.Offchain.Get())
		cast.Offchain = &p.offchain
	}
	return state, blockNumber, err
}
