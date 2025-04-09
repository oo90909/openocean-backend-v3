package gambit

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/abi3"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/gambit"
	"backend.v3/abis/generated/pyth"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	abi3ServerV1    = common.HexToAddress("0x709944a48cAf83535e43471680fDA4905FB3920a") // TODO fixed fow kava/polygonZk
	abi3ServerV1Abi = abis.Get(abi3.Abi3ServerV1ABI)
	dataFeedAbi, _  = abi.JSON(strings.NewReader(`[
        {
			"inputs": [],
			"name": "dapiNameHash",
			"outputs": [
				{
					"internalType": "bytes32",
					"name": "",
					"type": "bytes32"
				}
			],
			"stateMutability": "view",
			"type": "function"
		},
		{
			"inputs": [],
			"name": "read",
			"outputs": [
				{
					"internalType": "int224",
					"name": "value",
					"type": "int224"
				},
				{
					"internalType": "uint32",
					"name": "timestamp",
					"type": "uint32"
				}
			],
			"stateMutability": "view",
			"type": "function"
		}
    ]`))
	pythNetworkAbi, _ = abi.JSON(strings.NewReader(`[
        {
            "inputs": [
                {
                    "internalType": "bytes32",
                    "name": "id",
                    "type": "bytes32"
                }
            ],
            "name": "getEmaPriceUnsafe",
            "outputs": [
                {
                    "components": [
                        {
                            "internalType": "int64",
                            "name": "price",
                            "type": "int64"
                        },
                        {
                            "internalType": "uint64",
                            "name": "conf",
                            "type": "uint64"
                        },
                        {
                            "internalType": "int32",
                            "name": "expo",
                            "type": "int32"
                        },
                        {
                            "internalType": "uint256",
                            "name": "publishTime",
                            "type": "uint256"
                        }
                    ],
                    "internalType": "struct PythStructs.Price",
                    "name": "price",
                    "type": "tuple"
                }
            ],
            "stateMutability": "view",
            "type": "function"
        }
    ]`))
	pythAggregatorAbi = abis.Get(pyth.PythAggregatorABI)
)

type priceFeedVariant int

const (
	_ priceFeedVariant = iota
	priceFeedVariantKinetix
	priceFeedVaraintMycelium
	priceFeedVaraintZkera
	priceFeedVaraintNavigator
	priceFeedVaraintAmped
)

func (v V1Variant) calls(vault, pf, fast, oracle *multicall.Contract, variant priceFeedVariant, token common.Address) []*multicall.ContractCall {
	calls := []*multicall.ContractCall{
		vault.Call("stableTokens", token),      // set by governor, no event
		vault.Call("whitelistedTokens", token), // set by governor, no event
		vault.Call(fmt.Sprintf("%sAmounts", strings.ToLower(string(v))), token),
		vault.Call(fmt.Sprintf("max%sAmounts", v), token), // set by governor, no event
		vault.Call("bufferAmounts", token),                // set by governor, no event
		vault.Call("poolAmounts", token),
		vault.Call("reservedAmounts", token),
		vault.Call("tokenWeights", token), // set by governor, no event
		pf.Call("strictStableTokens", token),
		pf.Call("spreadBasisPoints", token),
		pf.Call("isAdjustmentAdditive", token),
		pf.Call("adjustmentBasisPoints", token),
	}
	if variant == priceFeedVaraintNavigator {
		calls = append(calls, pf.Call("adjustmentBasisPoints", token))
	} else {
		calls = append(calls, pf.Call("priceDecimals", token))
	}
	// handle price feed varaints
	switch variant {
	case priceFeedVariantKinetix:
		calls = append(calls, oracle.Call("read"), fast.Call("prices", token), fast.Call("favorFastPrice", token))
	case priceFeedVaraintMycelium:
		calls = append(calls, oracle.Call("latestAnswer"), fast.Call("prices", token), fast.Call("favorFastPrice0"))
	case priceFeedVaraintZkera:
		calls = append(calls, vault.Call("getMinPrice", token), vault.Call("getMaxPrice", token))
	case priceFeedVaraintNavigator:
		calls = append(calls, fast.Call("prices", token), fast.Call("favorFastPrice", token))
	default:
		calls = append(calls, oracle.Call("latestAnswer"), fast.Call("prices", token), fast.Call("favorFastPrice", token))
	}

	return calls
}

type gambitV1Protocol struct {
	protocol.BaseStatefulProtocol[gambitV1State]

	variant V1Variant
	tokens  []token.Token

	initialized     atomic.Bool
	gambit          common.Address
	priceFeed       common.Address
	fastPriceFeed   common.Address
	fastPriceEvents common.Address
	chainlinks      []common.Address
	chainlinkEvents []common.Address

	// for Kinetix/kava
	dataFeeds   []common.Address
	dataFeedIds []common.Hash

	// for Navigator
	pythNetwork  common.Address
	priceFeedIds []common.Hash
}

func (p *gambitV1Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)

	state := new(gambitV1State)
	state.SwapEnabled = raws[0].(bool)
	state.TotalTokenWeights = raws[1].(*big.Int)
	state.GambitSupply = raws[2].(*big.Int)

	state.Fee.StableSwapFeeBasisPoints = raws[3].(*big.Int)
	state.Fee.SwapFeeBasisPoints = raws[4].(*big.Int)
	state.Fee.StableTaxBasisPoints = raws[5].(*big.Int)
	state.Fee.TaxBasisPoints = raws[6].(*big.Int)
	state.Fee.MintBurnFeeBasisPoints = raws[7].(*big.Int)
	state.Fee.HasDynamicFees = raws[8].(bool)

	state.Price.SecondaryPriceEnabled = raws[9].(bool)
	state.Price.MaxStrictPriceDeviation = raws[10].(*big.Int)

	// handle price feed varaints
	var bias, offset int
	switch p.priceFeedVariant() {
	case priceFeedVaraintMycelium:
		state.Price.PriceDuration = raws[11].(*big.Int)
		state.Price.LastUpdatedAt = raws[12].(*big.Int)
		state.Price.MaxDeviationBasisPoints = raws[13].(*big.Int)
		state.Price.VariantFastPriceFeed = true
		state.Price.VolBasisPoints = raws[14].(*big.Int)
		bias = 14
		offset = 16
	case priceFeedVaraintZkera:
		bias = 10
		offset = 15
	default:
		state.Price.PriceDuration = raws[11].(*big.Int)
		state.Price.LastUpdatedAt = raws[12].(*big.Int)
		state.Price.MaxDeviationBasisPoints = raws[13].(*big.Int)
		state.Price.SpreadBasisPointsIfInactive = raws[14].(*big.Int)
		state.Price.SpreadBasisPointsIfChainError = raws[15].(*big.Int)
		state.Price.MaxPriceUpdateDelay = raws[16].(*big.Int)
		bias = 16
		offset = 16
	}

	state.Tokens = make([]*gambitV1Token, len(p.tokens))
	state.Price.Tokens = make([]*gambitV1PriceToken, len(p.tokens))
	for i := range p.tokens {
		state.Tokens[i] = &gambitV1Token{
			Stable:          raws[i*offset+bias+1].(bool),
			Whitelisted:     raws[i*offset+bias+2].(bool),
			Amounts:         raws[i*offset+bias+3].(*big.Int),
			MaxAmounts:      raws[i*offset+bias+4].(*big.Int),
			BufferAmounts:   raws[i*offset+bias+5].(*big.Int),
			PoolAmounts:     raws[i*offset+bias+6].(*big.Int),
			ReservedAmounts: raws[i*offset+bias+7].(*big.Int),
			Weights:         raws[i*offset+bias+8].(*big.Int),
		}
		state.Price.Tokens[i] = &gambitV1PriceToken{
			StrictStable:          raws[i*offset+bias+9].(bool),
			SpreadBasisPoints:     raws[i*offset+bias+10].(*big.Int),
			AdjustmentAdditive:    raws[i*offset+bias+11].(bool),
			AdjustmentBasisPoints: raws[i*offset+bias+12].(*big.Int),
			PriceDecimals:         raws[i*offset+bias+13].(*big.Int),
		}

		switch p.priceFeedVariant() {
		case priceFeedVariantKinetix:
			state.Price.Tokens[i].OraclePrice = raws[i*offset+bias+14].([]any)[0].(*big.Int)
			state.Price.Tokens[i].FastPrice = raws[i*offset+bias+15].(*big.Int)
			state.Price.Tokens[i].FavorFastPrice = raws[i*offset+bias+16].(bool)
			state.Tokens[i].MinPrice = state.Price.getPrice(i, false)
			state.Tokens[i].MaxPrice = state.Price.getPrice(i, true)
		case priceFeedVaraintZkera:
			state.Tokens[i].MinPrice = raws[i*offset+bias+14].(*big.Int)
			state.Tokens[i].MaxPrice = raws[i*offset+bias+15].(*big.Int)
		case priceFeedVaraintNavigator:
			state.Price.Tokens[i].FastPrice = raws[i*offset+bias+14].(*big.Int)
			state.Price.Tokens[i].FavorFastPrice = raws[i*offset+bias+15].(bool)
			data := (raws[i*offset+bias+16].(struct {
				Price       int64    `json:"price"`
				Conf        uint64   `json:"conf"`
				Expo        int32    `json:"expo"`
				PublishTime *big.Int `json:"publishTime"`
			}))
			e := big.NewInt(int64(data.Expo))
			state.Price.Tokens[i].PriceDecimals = e.Abs(e)
			state.Price.Tokens[i].OraclePrice = new(big.Int).SetUint64(uint64(data.Price))
			state.Tokens[i].MinPrice = state.Price.getPrice(i, false)
			state.Tokens[i].MaxPrice = state.Price.getPrice(i, true)
		default:
			state.Price.Tokens[i].OraclePrice = raws[i*offset+bias+14].(*big.Int)
			state.Price.Tokens[i].FastPrice = raws[i*offset+bias+15].(*big.Int)
			state.Price.Tokens[i].FavorFastPrice = raws[i*offset+bias+16].(bool)
			state.Tokens[i].MinPrice = state.Price.getPrice(i, false)
			state.Tokens[i].MaxPrice = state.Price.getPrice(i, true)
		}
	}

	return state
}

func (p *gambitV1Protocol) Calls() []*multicall.ContractCall {
	vault := multicall.NewContract(p.Address(), p.Abi)
	gambit := multicall.NewContract(p.gambit, abis.Erc20Abi)
	pf := multicall.NewContract(p.priceFeed, vaultPriceFeedAbi)
	fast := multicall.NewContract(p.fastPriceFeed, fastPriceFeedAbi)

	calls := []*multicall.ContractCall{
		vault.Call("isSwapEnabled"),
		vault.Call("totalTokenWeights"),
		gambit.Call("totalSupply"),
		vault.Call("stableSwapFeeBasisPoints"),
		vault.Call("swapFeeBasisPoints"),
		vault.Call("stableTaxBasisPoints"),
		vault.Call("taxBasisPoints"),
		vault.Call("mintBurnFeeBasisPoints"),
		vault.Call("hasDynamicFees"),
		pf.Call("isSecondaryPriceEnabled"),
		pf.Call("maxStrictPriceDeviation"),
	}

	// handle price feed varaints
	switch p.priceFeedVariant() {
	case priceFeedVaraintMycelium:
		calls = append(calls,
			fast.Call("priceDuration"),
			fast.Call("lastUpdatedAt"),
			fast.Call("maxDeviationBasisPoints"),
			fast.Call("volBasisPoints"),
		)
	case priceFeedVaraintZkera:
		break
	default:
		calls = append(calls,
			fast.Call("priceDuration"),
			fast.Call("lastUpdatedAt"),
			fast.Call("maxDeviationBasisPoints"),
			fast.Call("spreadBasisPointsIfInactive"),
			fast.Call("spreadBasisPointsIfChainError"),
			fast.Call("maxPriceUpdateDelay"),
		)
	}
	var pythNetwork *multicall.Contract
	if p.priceFeedVariant() == priceFeedVaraintNavigator {
		pythNetwork = multicall.NewContract(p.pythNetwork, &pythNetworkAbi)
	}
	for i, token := range p.tokens {
		switch p.priceFeedVariant() {
		case priceFeedVariantKinetix:
			dataFeed := multicall.NewContract(p.dataFeeds[i], &dataFeedAbi)
			calls = append(calls, p.variant.calls(vault, pf, fast, dataFeed, p.priceFeedVariant(), token.Address())...)
		case priceFeedVaraintZkera:
			calls = append(calls, p.variant.calls(vault, pf, fast, nil, p.priceFeedVariant(), token.Address())...)
		case priceFeedVaraintNavigator:
			calls = append(calls, append(
				p.variant.calls(vault, pf, fast, nil, p.priceFeedVariant(), token.Address()),
				pythNetwork.Call("getEmaPriceUnsafe", p.priceFeedIds[i]),
			)...)
		default:
			chainlink := multicall.NewContract(p.chainlinks[i], &abis.ChainlinkAbi)
			calls = append(calls, p.variant.calls(vault, pf, fast, chainlink, p.priceFeedVariant(), token.Address())...)
		}
	}
	return calls
}

func (p *gambitV1Protocol) priceFeedVariant() priceFeedVariant {
	if p.variant == V1VariantKinetix || p.variant == V1VariantQuick {
		return priceFeedVariantKinetix
	}
	switch p.Name() {
	case string(name.Mycelium):
		return priceFeedVaraintMycelium
	case string(name.Zkera):
		return priceFeedVaraintZkera
	case string(name.Navigator):
		return priceFeedVaraintNavigator
	case string(name.Amped):
		return priceFeedVaraintAmped
	default:
		return 0
	}
}

func (p *gambitV1Protocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *gambitV1Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := gasstation.GetOrDefault(p, 340_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, from, to, input), gas, nil
	}
}

func (p *gambitV1Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	_, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}
	receiver := p.Receiver(b, args)

	data, _ := p.Abi.Pack("swap", from.Address(), to.Address(), receiver)
	call := b.BuildCallWithTarget(data, p.Address())
	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *gambitV1Protocol) initialize() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				p.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				p.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				p.initialize()
			}()
		}
	}()

	p.Logger.Info().Msg("initialize")
	m := multicall.MulticallOfChain(p.ChainId())
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call(strings.ToLower(string(p.variant))),
		mc.Call("priceFeed"),
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	p.gambit = raws[0].(common.Address)
	p.priceFeed = raws[1].(common.Address)

	mc = multicall.NewContract(p.priceFeed, vaultPriceFeedAbi)
	if p.variant == V1VariantNavigator {
		calls = make([]*multicall.ContractCall, len(p.tokens)+2)
		calls[0] = mc.Call("secondaryPriceFeed")
		calls[1] = mc.Call("pythNetwork")
	} else {
		calls = make([]*multicall.ContractCall, len(p.tokens)+1)
		calls[0] = mc.Call("secondaryPriceFeed")
	}
	for i, t := range p.tokens {
		if p.variant == V1VariantKinetix || p.variant == V1VariantQuick {
			calls[i+1] = mc.Call("priceFeedProxies", t.Address())
		} else if p.variant == V1VariantNavigator {
			calls[i+2] = mc.Call("priceFeeds0", t.Address())
		} else {
			calls[i+1] = mc.Call("priceFeeds", t.Address())
		}
	}

	ctx, cancel = config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	p.fastPriceFeed = raws[0].(common.Address)
	if p.variant == V1VariantNavigator {
		p.pythNetwork = raws[1].(common.Address)
	}
	c, err := gambit.NewFastPriceFeedCaller(p.fastPriceFeed, p.ChainId().RpcClient())
	if err != nil {
		return
	}
	p.LogSubscriberConfig.Collaterals = []common.Address{p.gambit}
	if p.fastPriceFeed != constants.ZeroAddress {
		ctx, cancel = config.RpcContext()
		defer cancel()
		p.fastPriceEvents, err = c.FastPriceEvents(&bind.CallOpts{Context: ctx})
		if err != nil {
			return
		}
		p.LogSubscriberConfig.Collaterals = append(p.LogSubscriberConfig.Collaterals, p.fastPriceEvents)
	}

	switch p.priceFeedVariant() {
	case priceFeedVariantKinetix:
		err = p.initializeDatafeeds(m, raws[1:])
	case priceFeedVaraintZkera:
		p.LogSubscriberConfig.PollingBlocks = p.ChainId().BlocksInDuration(5 * time.Minute)
	case priceFeedVaraintNavigator:
		priceFeedIds := make([]common.Hash, len(raws))
		for i, raw := range raws[2:] {
			priceFeedIds[i] = raw.([32]byte)
		}
		p.priceFeedIds = priceFeedIds
	case priceFeedVaraintAmped:
		err = p.initializePyth(m, raws[1:])
	default:
		err = p.initializeChainlinks(m, raws[1:])
	}
	if err != nil {
		return
	}

	p.initialized.Store(true)
	return
}

func (p *gambitV1Protocol) initializeChainlinks(m *multicall.Multicall, raws []any) (err error) {
	chainlinks := make([]common.Address, len(p.tokens))
	calls := make([]*multicall.ContractCall, len(p.tokens))
	for i, raw := range raws {
		chainlink := raw.(common.Address)
		chainlinks[i] = chainlink
		calls[i] = multicall.NewContract(chainlink, &abis.ChainlinkAbi).Call("aggregator") // get the underlying chainlink aggregator
	}
	p.chainlinks = chainlinks

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	chainlinkEvents := make([]common.Address, len(p.tokens))
	for i, raw := range raws {
		chainlinkEvents[i] = raw.(common.Address)
	}
	p.chainlinkEvents = chainlinkEvents
	p.LogSubscriberConfig.Collaterals = append(p.LogSubscriberConfig.Collaterals, p.chainlinkEvents...)
	return
}

func (p *gambitV1Protocol) initializePyth(m *multicall.Multicall, raws []any) (err error) {
	chainlinks := make([]common.Address, len(raws))
	calls := make([]*multicall.ContractCall, len(raws)+1)
	for i, raw := range raws {
		chainlinks[i] = raw.(common.Address)
		pyth := multicall.NewContract(raw.(common.Address), pythAggregatorAbi)
		if i == 0 {
			calls[i] = pyth.Call("pyth")
		}
		calls[i+1] = pyth.Call("priceId")
	}
	p.chainlinks = chainlinks

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	p.pythNetwork = raws[0].(common.Address)
	dataFeedIds := make([]common.Hash, len(raws))
	for i, raw := range raws[1:] {
		dataFeedIds[i] = raw.([32]byte)
	}
	p.dataFeedIds = dataFeedIds
	p.LogSubscriberConfig.Collaterals = append(p.LogSubscriberConfig.Collaterals, p.pythNetwork)
	return
}

func (p *gambitV1Protocol) initializeDatafeeds(m *multicall.Multicall, raws []any) (err error) {
	dataFeeds := make([]common.Address, len(raws))
	calls := make([]*multicall.ContractCall, len(raws))
	for i, raw := range raws {
		dataFeeds[i] = raw.(common.Address)
		calls[i] = multicall.NewContract(raw.(common.Address), &dataFeedAbi).Call("dapiNameHash")
	}
	p.dataFeeds = dataFeeds

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}

	mc := multicall.NewContract(abi3ServerV1, abi3ServerV1Abi)
	for i, raw := range raws {
		calls[i] = mc.Call("dapiNameHashToDataFeedId", raw.([32]byte))
	}
	ctx, cancel = config.RpcContext()
	defer cancel()
	_, raws, err = m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}

	dataFeedIds := make([]common.Hash, len(raws))
	for i, raw := range raws {
		dataFeedIds[i] = raw.([32]byte)
	}
	p.dataFeedIds = dataFeedIds
	p.LogSubscriberConfig.Collaterals = append(p.LogSubscriberConfig.Collaterals, abi3ServerV1)
	return
}

func (p *gambitV1Protocol) tokenIndex(a common.Address) int {
	return slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == a })
}

func (p *gambitV1Protocol) processLog(s *gambitV1State, log *types.Log, header *types.Header) (*gambitV1State, error) {
	if log.Address != p.Address() {
		if log.Address == p.gambit && log.Topics[0] == abis.Erc20Abi.Events["Transfer"].ID {
			event := new(erc20.ERC20Transfer)
			if err := state.Unpack(event, "Transfer", abis.Erc20Abi, log); err != nil {
				return nil, err
			}
			c := s.clone()
			if event.From == constants.ZeroAddress {
				c.GambitSupply = new(big.Int).Add(c.GambitSupply, event.Value)
			} else if event.To == constants.ZeroAddress {
				c.GambitSupply = new(big.Int).Sub(c.GambitSupply, event.Value)
			}
			return c, nil
		} else if p.fastPriceEvents != constants.ZeroAddress && log.Address == p.fastPriceEvents && log.Topics[0] == fastPriceFeedAbi.Events["PriceUpdate"].ID {
			// handle fastPriceFeed events
			event := new(gambit.FastPriceFeedPriceUpdate)
			if err := state.Unpack(event, "PriceUpdate", fastPriceFeedAbi, log); err != nil {
				return nil, err
			}
			if i := p.tokenIndex(event.Token); i >= 0 {
				c := s.clone()
				c.Price.LastUpdatedAt = new(big.Int).SetUint64(header.Time)
				c.Price.Tokens[i].FastPrice = event.Price
				c.Tokens[i].MinPrice = c.Price.getPrice(i, false)
				c.Tokens[i].MaxPrice = c.Price.getPrice(i, true)
				return c, nil
			}
			return nil, nil
		} else if log.Address == abi3ServerV1 && log.Topics[0] == abi3ServerV1Abi.Events["UpdatedBeaconWithSignedData"].ID {
			event := new(abi3.Abi3ServerV1UpdatedBeaconWithSignedData)
			if err := state.Unpack(event, "UpdatedBeaconWithSignedData", abi3ServerV1Abi, log); err != nil {
				return nil, err
			}
			if i := slices.Index(p.dataFeedIds, event.BeaconId); i >= 0 {
				c := s.clone()
				c.Price.Tokens[i].OraclePrice = event.Value
				c.Tokens[i].MinPrice = c.Price.getPrice(i, false)
				c.Tokens[i].MaxPrice = c.Price.getPrice(i, true)
				return c, nil
			}
		} else if log.Address == p.pythNetwork && log.Topics[0] == pythAggregatorAbi.Events["PriceFeedUpdate"].ID {
			event := new(pyth.PythAggregatorPriceFeedUpdate)
			if err := state.Unpack(event, "PriceFeedUpdate", pythAggregatorAbi, log); err != nil {
				return nil, err
			}
			if i := slices.Index(p.dataFeedIds, event.Id); i >= 0 {
				c := s.clone()
				c.Price.Tokens[i].OraclePrice = big.NewInt(event.Price)
				c.Tokens[i].MinPrice = c.Price.getPrice(i, false)
				c.Tokens[i].MaxPrice = c.Price.getPrice(i, true)
				return c, nil
			}
		} else if i := slices.IndexFunc(p.chainlinkEvents, func(a common.Address) bool { return a == log.Address }); i >= 0 && log.Topics[0] == constants.ChainlinkAnswerUpdatedEventId {
			// handle chainlink events
			c := s.clone()
			c.Price.Tokens[i].OraclePrice = log.Topics[1].Big()
			c.Tokens[i].MinPrice = c.Price.getPrice(i, false)
			c.Tokens[i].MaxPrice = c.Price.getPrice(i, true)
			return c, nil
		}
	}

	switch log.Topics[0] {
	case p.Abi.Events["IncreaseUsdgAmount"].ID:
		event := new(gambit.VaultIncreaseUsdgAmount)
		if err := state.Unpack(event, "IncreaseUsdgAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseUsdgAmount"].ID:
		event := new(gambit.VaultDecreaseUsdgAmount)
		if err := state.Unpack(event, "DecreaseUsdgAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}
	case p.Abi.Events["IncreasePoolAmount"].ID:
		event := new(gambit.VaultIncreasePoolAmount)
		if err := state.Unpack(event, "IncreasePoolAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updatePoolAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreasePoolAmount"].ID:
		event := new(gambit.VaultDecreasePoolAmount)
		if err := state.Unpack(event, "DecreasePoolAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updatePoolAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}
	case p.Abi.Events["IncreaseReservedAmount"].ID:
		event := new(gambit.VaultIncreaseReservedAmount)
		if err := state.Unpack(event, "IncreaseReservedAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateReservedAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseReservedAmount"].ID:
		event := new(gambit.VaultDecreaseReservedAmount)
		if err := state.Unpack(event, "DecreaseReservedAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateReservedAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}

	case p.Abi.Events["IncreaseUsdmAmount"].ID:
		event := new(gambit.MetavaultIncreaseUsdmAmount)
		if err := state.Unpack(event, "IncreaseUsdmAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseUsdmAmount"].ID:
		event := new(gambit.MetavaultDecreaseUsdmAmount)
		if err := state.Unpack(event, "DecreaseUsdmAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}

	case p.Abi.Events["IncreaseUsdeAmount"].ID:
		event := new(gambit.EquityIncreaseUsdeAmount)
		if err := state.Unpack(event, "IncreaseUsdeAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseUsdeAmount"].ID:
		event := new(gambit.EquityDecreaseUsdeAmount)
		if err := state.Unpack(event, "DecreaseUsdeAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}

	case p.Abi.Events["IncreaseUsdqAmount"].ID:
		event := new(gambit.QuickIncreaseUsdqAmount)
		if err := state.Unpack(event, "IncreaseUsdqAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseUsdqAmount"].ID:
		event := new(gambit.QuickDecreaseUsdqAmount)
		if err := state.Unpack(event, "DecreaseUsdqAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}

	case p.Abi.Events["IncreaseUsdkAmount"].ID:
		event := new(gambit.KinetixIncreaseUsdkAmount)
		if err := state.Unpack(event, "IncreaseUsdkAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, event.Amount), nil
		}
	case p.Abi.Events["DecreaseUsdkAmount"].ID:
		event := new(gambit.KinetixDecreaseUsdkAmount)
		if err := state.Unpack(event, "DecreaseUsdkAmount", p.Abi, log); err != nil {
			return nil, err
		}
		if i := p.tokenIndex(event.Token); i >= 0 {
			return s.updateGambitAmounts(i, new(big.Int).Neg(event.Amount)), nil
		}

	default:
		return nil, nil
	}
	return nil, nil
}
