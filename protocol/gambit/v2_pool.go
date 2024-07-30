package gambit

import (
	"fmt"
	"math/big"
	"slices"
	goslices "slices"
	"strings"

	"backend.v3/abis/generated/gambit"
	"backend.v3/abis/generated/openocean"
	"backend.v3/config"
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

type routerPath struct {
	from         token.Token
	amount       *big.Int
	distribution trade.CallDistribution
	path         []common.Address
	firstInRoute bool
}

type GmxV2Protocol struct {
	protocol.BaseStatefulProtocol[gmxV2RfqState]

	dataStore    common.Address
	readerHelper common.Address
	vault        common.Address
	router       common.Address

	virtualMarketIdByte32 [32]byte
	//initialized           atomic.Bool
	tokens []token.Token

	offchain rfq.OffchainState[TokenPricesData]

	gmxV2State *GmxV2State
}

func (p *GmxV2Protocol) Tokens() []token.Token {
	return p.tokens
}

func (p *GmxV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)

	sIPoolAmount := [](*big.Int){raws[13].(*big.Int), raws[14].(*big.Int)}
	poolAmount := [](*big.Int){raws[15].(*big.Int), raws[16].(*big.Int)}
	state := &GmxV2State{
		SwapFeeFactorTrue:             raws[0].(*big.Int),
		SwapFeeFactorFalse:            raws[1].(*big.Int),
		UiFee:                         raws[2].(*big.Int),
		UiFeeFactor:                   raws[3].(*big.Int),
		SwapImpactExponentFactor:      raws[4].(*big.Int),
		SwapImpactFactorTrue:          raws[5].(*big.Int),
		SwapImpactFactorFalse:         raws[6].(*big.Int),
		VirtualInventoryForSwapsTrue:  raws[7].(*big.Int),
		VirtualInventoryForSwapsFalse: raws[8].(*big.Int),
		BaseGasLimit:                  raws[9].(*big.Int),
		MultiplierFactor:              raws[10].(*big.Int),
		EstimatedGasLimit:             raws[11].(*big.Int),
		SwapOrderGasLimitKey:          raws[12].(*big.Int),
		SwapImpactPoolAmount:          sIPoolAmount,
		PoolAmount:                    poolAmount,
		GasFeeBaseAmount:              raws[17].(*big.Int),
		GasFeePerOracle:               raws[18].(*big.Int),
	}
	return &gmxV2RfqState{
		GmxV2State: state,
		Offchain:   &p.offchain, // refer to the pointer in the protocol
	}
}

func (p *GmxV2Protocol) Calls() []*multicall.ContractCall {
	dataStoreC := multicall.NewContract(p.dataStore, DataStoreABI)
	conf, _ := config.Chain(p.ChainId().Name())
	calls := []*multicall.ContractCall{
		dataStoreC.Call("getUint", swapFeeFactorKey(true, p.Address())),
		dataStoreC.Call("getUint", swapFeeFactorKey(false, p.Address())),
		dataStoreC.Call("getUint", MAX_UI_FEE_FACTOR),
		dataStoreC.Call("getUint", uiFeeFactorKey(common.HexToAddress(conf.CallerContract))),
		dataStoreC.Call("getUint", swapImpactExponentFactorKey(p.Address())),
		dataStoreC.Call("getUint", swapImpactFactorKey(true, p.Address())),
		dataStoreC.Call("getUint", swapImpactFactorKey(false, p.Address())),
		dataStoreC.Call("getUint", virtualInventoryForSwapsKey(p.virtualMarketIdByte32, true)),
		dataStoreC.Call("getUint", virtualInventoryForSwapsKey(p.virtualMarketIdByte32, false)),
		dataStoreC.Call("getUint", ESTIMATED_GAS_FEE_BASE_AMOUNT),
		dataStoreC.Call("getUint", ESTIMATED_GAS_FEE_MULTIPLIER_FACTOR),
		dataStoreC.Call("getUint", SINGLE_SWAP_GAS_LIMIT_KEY),
		dataStoreC.Call("getUint", SWAP_ORDER_GAS_LIMIT_KEY),
		dataStoreC.Call("getUint", swapImpactPoolAmountKey(p.tokens[0].Address(), p.Address())),
		dataStoreC.Call("getUint", swapImpactPoolAmountKey(p.tokens[1].Address(), p.Address())),
		dataStoreC.Call("getUint", poolAmountKey(p.tokens[0].Address(), p.Address())),
		dataStoreC.Call("getUint", poolAmountKey(p.tokens[1].Address(), p.Address())),
		dataStoreC.Call("getUint", ESTIMATED_GAS_FEE_BASE_AMOUNT_V2_1_KEY),
		dataStoreC.Call("getUint", ESTIMATED_GAS_FEE_PER_ORACLE_PRICE_KEY),
	}

	return calls
}

func (p *GmxV2Protocol) Supports(t token.Token) bool {
	return goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *GmxV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	tokens := p.tokens
	i := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(to) })
	if i > 1 {
		i = i - 1 - j
	}
	if j > 1 {
		j = j - 1 - i
	}
	gas := gasstation.GetOrDefault(p, 180_000)

	offchain := state.Offchain.Get()
	if offchain == nil {
		return nil
	}

	p.gmxV2State = state.GmxV2State
	tokenPricesFrom := (*offchain)[strings.ToLower(tokens[i].Address().Hex())]
	tokenPricesTo := (*offchain)[strings.ToLower(tokens[j].Address().Hex())]

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return p.gmxV2State.compute(i, j, input, tokenPricesFrom, tokenPricesTo, p.virtualMarketIdByte32), gas, nil
	}
}

func (p *GmxV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	//receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *routerPath
	if v, ok := args.PrevValues()["gmxV2Path"]; ok {
		path = v.(*routerPath)
		path.path = append(path.path, p.Address())
	} else {
		path = &routerPath{
			from:         from,
			amount:       amount,
			distribution: b.Distribution(),
			path:         []common.Address{p.Address()},
			firstInRoute: b.FirstInRoute,
		}
	}
	if singleRoute, _ := b.SingleAndDirectRoute(); singleRoute && len(args.Next) == 1 {
		if _, ok := args.Next[0].(*GmxV2Protocol); ok {
			args.Values()["gmxV2Path"] = path
			return
		}
	}

	fromAddress := path.from.Address() // first
	initialCollateralToken := fromAddress
	state := p.gmxV2State
	executionFee := state.executionFee(len(path.path), b.Request.GasPrice)
	b.SetGmxExecutionFee(executionFee)

	value := executionFee
	if path.from.Native() {
		value = new(big.Int).Add(value, path.amount)
		initialCollateralToken = token.EtherOnChain(p.ChainId()).Wrapped().Address()
	}

	sendMint, _ := p.Abi.Pack("sendWnt", p.vault, value)

	multicall := [][](byte){
		sendMint,
	}
	fmt.Print(path.from.Native(), path.from.Address())
	if !path.from.Native() {
		sendTokens, _ := p.Abi.Pack("sendTokens", fromAddress, p.vault, path.amount)
		multicall = append(multicall, sendTokens)
	}

	createOrder, _ := p.Abi.Pack("createOrder",
		gambit.IBaseOrderUtilsCreateOrderParams{
			Addresses: gambit.IBaseOrderUtilsCreateOrderParamsAddresses{
				Receiver:               b.Receiver(),
				CancellationReceiver:   b.Receiver(),
				InitialCollateralToken: initialCollateralToken,
				CallbackContract:       constants.ZeroAddress,
				Market:                 constants.ZeroAddress,
				SwapPath:               path.path,
				UiFeeReceiver:          constants.ZeroAddress,
			},
			Numbers: gambit.IBaseOrderUtilsCreateOrderParamsNumbers{
				SizeDeltaUsd:                 constants.BigZero,
				InitialCollateralDeltaAmount: constants.BigZero,
				TriggerPrice:                 constants.BigZero,
				AcceptablePrice:              constants.BigZero,
				ExecutionFee:                 executionFee,
				CallbackGasLimit:             constants.BigZero,
				MinOutputAmount:              new(big.Int).Sub(args.Output, new(big.Int).Div(new(big.Int).Mul(args.Output, new(big.Int).SetInt64(int64(b.Request.Slippage))), constants.FeeDenominator)),
			},
			OrderType:                uint8(0),
			DecreasePositionSwapType: uint8(0),
			IsLong:                   false,
			ShouldUnwrapNativeToken:  to.Native(),
			AutoCancel:               false,
			ReferralCode:             constants.HashZero,
		},
	)
	multicall = append(multicall, createOrder)
	data, _ := p.Abi.Pack("multicall", multicall)

	call := b.BuildCallWithTargetAndValue(data, common.HexToAddress(p.Factory().Id()), value)
	bias := big.NewInt(4*2 + 32*12)

	if path.from.Native() {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(path.from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(path.from, p.router, amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(path.from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (p *GmxV2Protocol) setTokenPrice(tickerts []TickertsApi) {

	prices := make(TokenPricesData, len(tickerts))
	for i := range tickerts {
		t := &Tickerts{
			min: toBig(tickerts[i].MinPrice),
			max: toBig(tickerts[i].MaxPrice),
		}
		prices[strings.ToLower(tickerts[i].TokenAddress)] = *t
	}

	p.offchain.Set(&prices)
}

func toBig(str string) *big.Int {
	res, _ := new(big.Int).SetString(str, 0)
	return res
}
