package staking

import (
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var arberaWeightedAbi, _ = abi.JSON(strings.NewReader(`[
	{
        "inputs": [],
        "name": "getAllAssets",
        "outputs": [
            {
                "components": [
                    {
                        "internalType": "address",
                        "name": "token",
                        "type": "address"
                    },
                    {
                        "internalType": "uint256",
                        "name": "weighting",
                        "type": "uint256"
                    },
                    {
                        "internalType": "uint256",
                        "name": "basePriceUSDX96",
                        "type": "uint256"
                    },
                    {
                        "internalType": "address",
                        "name": "c1",
                        "type": "address"
                    },
                    {
                        "internalType": "uint256",
                        "name": "q1",
                        "type": "uint256"
                    }
                ],
                "internalType": "struct IDecentralizedIndex.IndexAssetInfo[]",
                "name": "",
                "type": "tuple[]"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
    {
        "inputs": [],
        "name": "totalSupply",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "fees",
        "outputs": [
            {
                "internalType": "uint16",
                "name": "burn",
                "type": "uint16"
            },
            {
                "internalType": "uint16",
                "name": "bond",
                "type": "uint16"
            },
            {
                "internalType": "uint16",
                "name": "debond",
                "type": "uint16"
            },
            {
                "internalType": "uint16",
                "name": "buy",
                "type": "uint16"
            },
            {
                "internalType": "uint16",
                "name": "sell",
                "type": "uint16"
            },
            {
                "internalType": "uint16",
                "name": "partner",
                "type": "uint16"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "config",
        "outputs": [
            {
                "internalType": "address",
                "name": "partner",
                "type": "address"
            },
            {
                "internalType": "bool",
                "name": "hasTransferTax",
                "type": "bool"
            },
            {
                "internalType": "bool",
                "name": "blacklistTKNpTKNPoolV2",
                "type": "bool"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [
            {
                "internalType": "address",
                "name": "_token",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "_amount",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_amountMintMin",
                "type": "uint256"
            }
        ],
        "name": "bond",
        "outputs": [],
        "stateMutability": "nonpayable",
        "type": "function"
    },
	{
        "inputs": [
            {
                "internalType": "uint256",
                "name": "_amount",
                "type": "uint256"
            },
            {
                "internalType": "address[]",
                "name": "",
                "type": "address[]"
            },
            {
                "internalType": "uint8[]",
                "name": "",
                "type": "uint8[]"
            }
        ],
        "name": "debond",
        "outputs": [],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

var DEN = big.NewInt(10000)

type Asset struct {
	Token           common.Address `json:"token"`
	Weighting       *big.Int       `json:"weighting"`
	BasePriceUSDX96 *big.Int       `json:"basePriceUSDX96"`
	C1              common.Address `json:"c1"`
	Q1              *big.Int       `json:"q1"`
}

type ArberaWrapperFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	protocols map[string]protocol.Protocol
}

func NewArberaWrapperFactory(ctx protocol.Context, name name.ProtocolName, manager common.Address) protocol.Factory {
	f := &ArberaWrapperFactory{}
	f.EnsureBaseFactory(ctx, manager, name)
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{f.Address}, nil)
	f.Abi = abis.Get(staking.ArberaIndexManagerABI)
	f.protocols = make(map[string]protocol.Protocol)
	f.Flgs.Wrapping = true
	return f
}

func (f *ArberaWrapperFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.refreshIndexs()
}

func (f *ArberaWrapperFactory) refreshIndexs() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(10 * time.Second)
				f.refreshIndexs()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Minute)) // auto refresh after an hour
				f.refreshIndexs()
			}()
		}
	}()

	caller, err := staking.NewArberaIndexManagerCaller(f.Address, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	allIndexes, err := caller.AllIndexes(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	var wrappedTokens []common.Address
	var calls []*multicall.ContractCall
	for _, item := range allIndexes {
		if item.Verified {
			wrappedTokens = append(wrappedTokens, item.Index)
			calls = append(calls, multicall.NewContract(item.Index, &arberaWeightedAbi).Call("getAllAssets"))
		}
	}
	raws := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
	tl := token.TokenLocatorOfChain(f.ChainId())

	current := set.NewMapSet[string]()
	for key := range f.protocols {
		current.Add(key)
	}
	for i, raw := range raws {
		var assets []Asset
		abi.ConvertType(raw, &assets)
		for _, asset := range assets {
			token, _ := tl.MustLocate(asset.Token)
			wrapper, _ := tl.MustLocate(wrappedTokens[i])
			token0, token1 := token, wrapper
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
			if current.Has(pair) {
				current.Remove(pair)
				continue
			}
			p := f.createProtocol(token, wrapper)
			f.protocols[pair] = p
			current.Remove(pair)
		}
	}

	current.Range(func(key string) bool {
		delete(f.protocols, key)
		return true
	})
	return
}

func (f *ArberaWrapperFactory) createProtocol(token, wrapper token.Token) *arberaProtocol {
	p := &arberaProtocol{asset: token, wrapper: wrapper}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{wrapper.Address()}, nil) //log
	p.LogSubscriberConfig.PollingBlocks = f.Context().ChainId().BlocksInDuration(5 * time.Minute)
	p.EnsureBaseProtocol(f, wrapper.Address())
	p.Abi = &arberaWeightedAbi
	p.Flgs.Sendable = true
	return p
}

func (f *ArberaWrapperFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	p := f.protocols[pair]
	if p != nil {
		return []protocol.Protocol{p}
	}
	return nil
}

type arberaState struct {
	TotalSupply    *big.Int `json:"ts"`
	BondFee        *big.Int `json:"bf"`
	DebondFee      *big.Int `json:"df"`
	TokenCurSupply *big.Int `json:"tcs"`
	BuyFee         *big.Int `json:"buf"`
	SellFee        *big.Int `json:"sf"`
	HasTransferTax bool     `json:"htt"`
}

func (s *arberaState) bond(amount *big.Int) *big.Int {
	if s.TotalSupply.Sign() == 0 || s.TokenCurSupply.Sign() == 0 {
		return constants.BigZero
	}
	tokenAmtSupplyRatioX96 := new(big.Int).Div(new(big.Int).Mul(amount, constants.Q96), s.TokenCurSupply)
	tokensMinted := new(big.Int).Div(new(big.Int).Mul(s.TotalSupply, tokenAmtSupplyRatioX96), constants.Q96)
	feeTokens := new(big.Int).Div(new(big.Int).Mul(tokensMinted, s.BondFee), DEN)
	return new(big.Int).Sub(tokensMinted, feeTokens)
}

func (s *arberaState) debond(amount *big.Int) *big.Int {
	isLastOut := new(big.Int).Div(new(big.Int).Mul(s.TotalSupply, big.NewInt(98)), big.NewInt(100)).Cmp(amount) <= 0
	amountAfterFee := amount
	if !isLastOut {
		amountAfterFee = new(big.Int).Mul(amount, new(big.Int).Sub(DEN, s.DebondFee))
		amountAfterFee = amountAfterFee.Div(amountAfterFee, DEN)
	}
	percAfterFeeX96 := new(big.Int).Div(new(big.Int).Mul(amountAfterFee, constants.Q96), s.TotalSupply)
	debondAmount := new(big.Int).Div(new(big.Int).Mul(s.TokenCurSupply, percAfterFeeX96), constants.Q96)
	if debondAmount.Sign() > 0 {
		return debondAmount
	}
	return constants.BigZero
}

type arberaProtocol struct {
	protocol.BaseStatefulProtocol[arberaState]

	asset   token.Token
	wrapper token.Token
}

func (p *arberaProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &arberaState{
		TotalSupply:    raws[0].(*big.Int),
		BondFee:        new(big.Int).SetUint64(uint64(raws[1].([]any)[1].(uint16))),
		DebondFee:      new(big.Int).SetUint64(uint64(raws[1].([]any)[2].(uint16))),
		TokenCurSupply: raws[2].(*big.Int),
	}
}

func (p *arberaProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	amc := multicall.NewContract(p.asset.Address(), abis.Erc20Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("fees"),
		amc.Call("balanceOf", p.Address()),
	}
}

func (p *arberaProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *arberaProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(110_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.asset.Equals(from) {
			output = state.bond(input)
		} else {
			output = state.debond(input)
		}
		return output, gas, nil
	}
}

func (p *arberaProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	if p.asset.Equals(from) {
		data, _ := p.Abi.Pack("bond", p.asset.Address(), amount, constants.BigZero)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4 + 32)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		data, _ := p.Abi.Pack("debond", amount, []common.Address{}, []uint8{})
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
