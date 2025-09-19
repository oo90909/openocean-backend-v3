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
	"github.com/holiman/uint256"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var capOracleAbi, _ = abi.JSON(strings.NewReader(`[
     {
        "inputs": [
            {
                "internalType": "address",
                "name": "_asset",
                "type": "address"
            }
        ],
        "name": "getPrice",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "price",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "lastUpdated",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var RAY_PRECISION = constants.U256Pows[27]

type CapTokenProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	oralce    common.Address
	protocols map[string]protocol.Protocol
}

func NewCapTokenProtocolFactory(ctx protocol.Context, name name.ProtocolName, address, oracle common.Address) protocol.Factory {
	f := &CapTokenProtocolFactory{oralce: oracle}
	f.EnsureBaseFactory(ctx, address, name)
	f.EnsureStatefulLogSubscriber(ctx, nil, nil)
	f.Abi = abis.Get(staking.CapTokenABI)
	f.protocols = make(map[string]protocol.Protocol)
	f.Flgs.Wrapping = true
	return f
}

func (f *CapTokenProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.refreshAssets()
}

func (f *CapTokenProtocolFactory) refreshAssets() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(10 * time.Second)
				f.refreshAssets()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.refreshAssets()
			}()
		}
	}()

	caller, err := staking.NewCapTokenCaller(f.Address, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	assets, err := caller.Assets(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(f.ChainId())

	current := set.NewMapSet[string]()
	for key := range f.protocols {
		current.Add(key)
	}
	for _, asset := range assets {
		token, _ := tl.MustLocate(asset)
		wrapper, _ := tl.MustLocate(f.Address)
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

	current.Range(func(key string) bool {
		delete(f.protocols, key)
		return true
	})
	return
}

func (f *CapTokenProtocolFactory) createProtocol(token, capToken token.Token) *capTokenProtocol {
	p := &capTokenProtocol{asset: token, cap: capToken}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.Context().ChainId().BlocksInDuration(10 * time.Second)
	p.EnsureBaseProtocol(f, f.Address)
	p.Abi = abis.Get(staking.CapTokenABI)
	p.Flgs.Sendable = true
	return p
}

func (f *CapTokenProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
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

type capTokenState struct {
	AssetPrice    *big.Int                `json:"ap"`
	CapPrice      *big.Int                `json:"cp"`
	CapSupply     *big.Int                `json:"cs"`
	AssetSupplies *big.Int                `json:"as"`
	Whitelisted   bool                    `json:"wl"`
	Fee           *staking.IMinterFeeData `json:"fee"`
}

func (s *capTokenState) amountOut(amountIn *big.Int, mint bool, assetDecimals, capDecimals uint8) *big.Int {
	amount := uint256.MustFromBig(amountIn)
	amountOutBeforeFee, newRatio := s.amountOutBeforeFee(amount, mint, assetDecimals, capDecimals)
	if s.Whitelisted {
		return amountOutBeforeFee.ToBig()
	} else {
		out, _ := s.applyFeeSlopes(mint, amountOutBeforeFee, newRatio)
		return out.ToBig()
	}
}

func (s *capTokenState) applyFeeSlopes(mint bool, amountOutBeforeFee, ratio *uint256.Int) (amount, fee *uint256.Int) {
	rate := new(uint256.Int)
	feesSlope0 := uint256.MustFromBig(s.Fee.Slope0)
	feesSlope1 := uint256.MustFromBig(s.Fee.Slope1)
	feesMinMintFee := uint256.MustFromBig(s.Fee.MinMintFee)
	feesOptimalRatio := uint256.MustFromBig(s.Fee.OptimalRatio)
	feesMintKinkRatio := uint256.MustFromBig(s.Fee.MintKinkRatio)
	feesBurnKinkRatio := uint256.MustFromBig(s.Fee.BurnKinkRatio)
	if mint {
		rate = feesMinMintFee
		if ratio.Gt(feesOptimalRatio) {
			if ratio.Gt(feesMintKinkRatio) {
				excessRatio := new(uint256.Int).Sub(ratio, feesMintKinkRatio)
				rateTmp := new(uint256.Int).Mul(feesSlope1, excessRatio)
				rateTmp = rateTmp.Div(rateTmp, new(uint256.Int).Sub(RAY_PRECISION, feesMintKinkRatio))
				rate = rate.Add(rate, feesSlope0)
				rate = rate.Add(rate, rateTmp)
			} else {
				rateTmp := new(uint256.Int).Sub(ratio, feesOptimalRatio)
				rateTmp = rateTmp.Mul(feesSlope0, rateTmp)
				rateTmp = rateTmp.Div(rateTmp, new(uint256.Int).Sub(feesMintKinkRatio, feesOptimalRatio))
				rate = rate.Add(rate, rateTmp)
			}
		}
	} else {
		if ratio.Lt(feesOptimalRatio) {
			if ratio.Lt(feesBurnKinkRatio) {
				excessRatio := new(uint256.Int).Sub(feesBurnKinkRatio, ratio)
				rateTmp := new(uint256.Int).Mul(feesSlope1, excessRatio)
				rateTmp = rateTmp.Div(rateTmp, feesBurnKinkRatio)
				rate = new(uint256.Int).Add(feesSlope0, rateTmp)
			} else {
				rateTmp := new(uint256.Int).Sub(feesOptimalRatio, ratio)
				rateTmp = rateTmp.Mul(feesSlope0, rateTmp)
				rate = new(uint256.Int).Div(rateTmp, new(uint256.Int).Sub(feesOptimalRatio, feesBurnKinkRatio))
			}
		}
	}
	if rate.Gt(RAY_PRECISION) {
		rate = RAY_PRECISION
	}
	fee = new(uint256.Int).Div(new(uint256.Int).Mul(amountOutBeforeFee, rate), RAY_PRECISION)
	amount = new(uint256.Int).Sub(amountOutBeforeFee, fee)
	return amount, fee
}

func (s *capTokenState) amountOutBeforeFee(amountIn *uint256.Int, mint bool, assetDecimals, capDecimals uint8) (amountOutBeforeFee, newRatio *uint256.Int) {
	assetPrice := uint256.MustFromBig(s.AssetPrice)
	capPrice := uint256.MustFromBig(s.CapPrice)

	assetDecimalsPow := constants.U256Pows[assetDecimals]
	capDecimalsPow := constants.U256Pows[capDecimals]

	capSupply := uint256.MustFromBig(s.CapSupply)
	capValue := new(uint256.Int).Div(new(uint256.Int).Mul(capSupply, capPrice), capDecimalsPow)
	assetSupplies := uint256.MustFromBig(s.AssetSupplies)
	allocationValue := new(uint256.Int).Div(new(uint256.Int).Mul(assetSupplies, assetPrice), assetDecimalsPow)

	if mint {
		assetValue := new(uint256.Int).Div(new(uint256.Int).Mul(amountIn, assetPrice), assetDecimalsPow)
		if capSupply.IsZero() {
			newRatio = constants.U256Zero
			amountOutBeforeFee = new(uint256.Int).Div(new(uint256.Int).Mul(assetValue, capDecimalsPow), assetPrice)
		} else {
			newRatio = new(uint256.Int).Add(allocationValue, assetValue)
			newRatio = newRatio.Mul(newRatio, RAY_PRECISION)
			newRatio = newRatio.Div(newRatio, new(uint256.Int).Add(capValue, assetValue))
			amountOutBeforeFee = new(uint256.Int).Div(new(uint256.Int).Mul(assetValue, capDecimalsPow), capPrice)
		}
	} else {
		assetValue := new(uint256.Int).Div(new(uint256.Int).Mul(amountIn, capPrice), capDecimalsPow)
		if amountIn.Eq(capSupply) {
			newRatio = RAY_PRECISION
			amountOutBeforeFee = new(uint256.Int).Div(new(uint256.Int).Mul(assetValue, assetDecimalsPow), assetPrice)
		} else {
			if allocationValue.Lt(assetValue) || capValue.Lt(assetValue) || capValue.Eq(assetValue) {
				newRatio = constants.U256Zero
			} else {
				newRatio = new(uint256.Int).Sub(allocationValue, assetValue)
				newRatio = newRatio.Mul(newRatio, RAY_PRECISION)
				newRatio = newRatio.Div(newRatio, new(uint256.Int).Sub(capValue, assetValue))
			}
			amountOutBeforeFee = new(uint256.Int).Div(new(uint256.Int).Mul(assetValue, assetDecimalsPow), assetPrice)
		}
	}
	return amountOutBeforeFee, newRatio
}

type capTokenProtocol struct {
	protocol.BaseStatefulProtocol[capTokenState]

	asset token.Token
	cap   token.Token
}

func (p *capTokenProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	var fee staking.IMinterFeeData
	abi.ConvertType(raws[5], &fee)
	return &capTokenState{
		AssetPrice:    raws[0].([]any)[0].(*big.Int),
		CapPrice:      raws[1].([]any)[0].(*big.Int),
		CapSupply:     raws[2].(*big.Int),
		AssetSupplies: raws[3].(*big.Int),
		Whitelisted:   raws[4].(bool),
		Fee:           &fee,
	}
}

func (p *capTokenProtocol) Calls() []*multicall.ContractCall {
	omc := multicall.NewContract(p.Factory().(*CapTokenProtocolFactory).oralce, &capOracleAbi)
	mc := multicall.NewContract(p.Address(), p.Abi)
	conf, _ := config.Chain(p.ChainId().Name())
	caller := common.HexToAddress(conf.CallerContract)
	return []*multicall.ContractCall{
		omc.Call("getPrice", p.asset.Address()),
		omc.Call("getPrice", p.cap.Address()),
		mc.Call("totalSupply"),
		mc.Call("totalSupplies", p.asset.Address()),
		mc.Call("whitelisted", caller),
		mc.Call("getFeeData", p.asset.Address()),
	}
}

func (p *capTokenProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.cap.Equals(t)
}

func (p *capTokenProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(250_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.asset.Equals(from) {
			output = state.amountOut(input, true, p.asset.Decimals(), p.cap.Decimals())
		} else {
			output = state.amountOut(input, false, p.asset.Decimals(), p.cap.Decimals())
		}
		return output, gas, nil
	}
}

func (p *capTokenProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	bias := big.NewInt(4 + 32)

	if p.asset.Equals(from) {
		data, _ := p.Abi.Pack("mint", from.Address(), amount, constants.BigZero, receiver, constants.Deadline)
		call := b.BuildCallWithTarget(data, p.Address())
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		data, _ := p.Abi.Pack("burn", to.Address(), amount, constants.BigZero, receiver, constants.Deadline)
		call := b.BuildCallWithTarget(data, p.Address())
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
