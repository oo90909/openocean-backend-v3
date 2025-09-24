package staking

import (
	"math/big"
	"strings"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/KyberNetwork/int256"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var etherfiL2OracleAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [],
        "name": "latestRoundData",
        "outputs": [
            {
                "internalType": "uint80",
                "name": "roundId",
                "type": "uint80"
            },
            {
                "internalType": "int256",
                "name": "answer",
                "type": "int256"
            },
            {
                "internalType": "uint256",
                "name": "startedAt",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "updatedAt",
                "type": "uint256"
            },
            {
                "internalType": "uint80",
                "name": "answeredInRound",
                "type": "uint80"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "decimals",
        "outputs": [
            {
                "internalType": "uint8",
                "name": "",
                "type": "uint8"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var etherfiL2RateLimiterAbi, _ = abi.JSON(strings.NewReader(`[
	{
        "inputs": [],
        "name": "limit",
        "outputs": [
            {
                "internalType": "uint64",
                "name": "capacity",
                "type": "uint64"
            },
            {
                "internalType": "uint64",
                "name": "remaining",
                "type": "uint64"
            },
            {
                "internalType": "uint64",
                "name": "lastRefill",
                "type": "uint64"
            },
            {
                "internalType": "uint64",
                "name": "refillRate",
                "type": "uint64"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var (
	PRECISION         = constants.U256Pows[18]
	PRECISION_SUB_ONE = new(uint256.Int).Sub(PRECISION, constants.U256One)
)

type EtherfiL2ProtocolFactory struct {
	protocol.BaseFactory

	asset    token.Token
	wrapper  token.Token
	protocol *etherfiL2Protocol
}

func NewEtherfiL2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, asset, wrapper token.Token) protocol.Factory {
	f := &EtherfiL2ProtocolFactory{asset: asset, wrapper: wrapper}
	f.EnsureBaseFactory(ctx, address, name)

	w := &etherfiL2Protocol{asset: asset, wrapper: wrapper}
	w.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, nil)
	w.EnsureBaseProtocol(f, address)
	w.Abi = abis.Get(staking.EtherfiL2ExchangePoolABI)
	w.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(30 * time.Second)
	f.protocol = w

	return f
}

func (f *EtherfiL2ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	go f.protocol.initialize()
}

func (f *EtherfiL2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.asset.Equals(from) && f.wrapper.Equals(to) {
		p := f.protocol
		if p.initialized.Load() && p.Supports(from) && p.Supports(to) {
			return []protocol.Protocol{p}
		}
	}
	return nil
}

type etherfiL2State struct {
	FreshPeriod       *big.Int `json:"fp"`
	DepositFee        *big.Int `json:"df"`
	OracleAnswer      *big.Int `json:"oa"`
	OracleUpdatedAt   *big.Int `json:"oua"`
	OracleDecimals    uint8    `json:"od"`
	LimiterLastRefill uint64   `json:"llr"`
	LimiterRefillRate uint64   `json:"lrr"`
	LimiterRemaining  uint64   `json:"lr"`
	LimiterCapacity   uint64   `json:"lc"`
}

func (s *etherfiL2State) getConversionAmount(amount *big.Int, rateLimiter common.Address) *big.Int {
	amountIn := uint256.MustFromBig(amount)
	freshPeriod := uint256.MustFromBig(s.FreshPeriod)
	depositFee := uint256.MustFromBig(s.DepositFee)

	rate, lastUpdated := s.getRateAndLastUpdated()
	now := uint256.MustFromBig(big.NewInt(time.Now().Unix())) // use local timestamp to simulate block.timstamp
	if new(uint256.Int).Add(lastUpdated, freshPeriod).Lt(now) {
		return constants.BigZero
	}

	feeAmount := new(uint256.Int).Mul(amountIn, depositFee)
	feeAmount = new(uint256.Int).Add(feeAmount, PRECISION_SUB_ONE)
	feeAmount = new(uint256.Int).Div(feeAmount, PRECISION)
	amountInAfterFee := new(uint256.Int).Sub(amountIn, feeAmount)
	amountOut := new(uint256.Int).Div(new(abis.Uint256).Mul(amountInAfterFee, PRECISION), rate)
	if rateLimiter != constants.ZeroAddress {
		if !s.updateRateLimit(amountIn, amountOut) {
			return constants.BigZero
		}
	}
	return amountOut.ToBig()
}

func (s *etherfiL2State) updateRateLimit(amountIn, amountOut *uint256.Int) bool {
	now := uint64(time.Now().Unix()) // use local timestamp to simulate block.timstamp
	consumedAmount := new(uint256.Int).Add(amountIn, amountOut)
	consumedAmount = new(uint256.Int).Add(consumedAmount, constants.U256Pows[12])
	consumedAmount = new(uint256.Int).Sub(consumedAmount, constants.U256One)
	consumedAmount = new(uint256.Int).Div(consumedAmount, constants.U256Pows[12])

	lastRefill := s.LimiterLastRefill
	refillRate := s.LimiterRefillRate
	remaining := s.LimiterRemaining
	capacity := s.LimiterCapacity
	if lastRefill > now {
		return false
	}
	delta := now - lastRefill
	tokens := delta * refillRate
	newRemaining := remaining + tokens
	if newRemaining > capacity {
		remaining = capacity
	} else {
		remaining = newRemaining
	}
	return remaining > consumedAmount.Uint64()
}

func (s *etherfiL2State) getRateAndLastUpdated() (*uint256.Int, *uint256.Int) {
	answer := int256.MustFromBig(s.OracleAnswer)
	updateAt := uint256.MustFromBig(s.OracleUpdatedAt)
	if answer.Lte(int256.NewInt(0)) {
		return nil, constants.U256Zero
	}

	oracleDecimals := s.OracleDecimals
	rate := uint256.MustFromBig(answer.ToBig())
	rate = new(uint256.Int).Mul(rate, constants.U256Pows[18])
	rate = new(uint256.Int).Div(rate, constants.U256Pows[oracleDecimals])
	return rate, updateAt
}

type etherfiL2Protocol struct {
	protocol.BaseStatefulProtocol[etherfiL2State]

	initialized  atomic.Bool
	rateProvider common.Address
	rateOracle   common.Address
	rateLimiter  common.Address
	asset        token.Token
	wrapper      token.Token
}

func (p *etherfiL2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	var parameters staking.IL2ExchangeRateProviderRateParameters
	abi.ConvertType(raws[0], &parameters)
	if parameters.RateOracle != p.rateOracle {
		p.initialized.Store(false)
	}
	state := &etherfiL2State{
		DepositFee:      new(big.Int).SetUint64(uint64(parameters.DepositFee)),
		FreshPeriod:     new(big.Int).SetUint64(uint64(parameters.FreshPeriod)),
		OracleAnswer:    raws[1].([]any)[1].(*big.Int),
		OracleUpdatedAt: raws[1].([]any)[3].(*big.Int),
		OracleDecimals:  raws[2].(uint8),
	}
	if p.rateLimiter != constants.ZeroAddress {
		state.LimiterCapacity = raws[3].([]any)[0].(uint64)
		state.LimiterRemaining = raws[3].([]any)[1].(uint64)
		state.LimiterLastRefill = raws[3].([]any)[2].(uint64)
		state.LimiterRefillRate = raws[3].([]any)[3].(uint64)
	}
	return state
}

func (p *etherfiL2Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.rateProvider, abis.Get(staking.EtherfiL2ExchangeRateProviderABI))
	roc := multicall.NewContract(p.rateOracle, &etherfiL2OracleAbi)
	calls := []*multicall.ContractCall{
		mc.Call("getRateParameters", p.asset.Address()),
		roc.Call("latestRoundData"),
		roc.Call("decimals"),
	}
	if p.rateLimiter != constants.ZeroAddress {
		calls = append(calls, multicall.NewContract(p.rateLimiter, &etherfiL2RateLimiterAbi).Call("limit"))
	}
	return calls
}

func (p *etherfiL2Protocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *etherfiL2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := constants.BigZero
		if p.rateOracle != constants.ZeroAddress && p.initialized.Load() {
			output = state.getConversionAmount(input, p.rateLimiter)
		}
		return output, gas, nil
	}
}

func (p *etherfiL2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("deposit", from.Address(), amount, constants.BigZero)
	bias := big.NewInt(4 + 32)
	var call openocean.IOpenOceanCallerCallDescription
	if from.Native() {
		call = b.BuildCallWithTargetAndValue(data, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		call = b.BuildCallWithTarget(data, p.Address())
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (p *etherfiL2Protocol) initialize() (err error) {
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
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				p.initialize()
			}()
		}
	}()

	p.Logger.Info().Msg("initialize pool")
	poolCaller, err := staking.NewEtherfiL2ExchangePoolCaller(p.Address(), p.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()

	rateProvider, err := poolCaller.GetL2ExchangeRateProvider(&bind.CallOpts{Context: ctx})
	if err != nil {
		return err
	}
	p.rateProvider = rateProvider

	rateLimiter, err := poolCaller.GetRateLimiter(&bind.CallOpts{Context: ctx})
	if err != nil {
		return err
	}
	p.rateLimiter = rateLimiter

	rateProviderCaller, err := staking.NewEtherfiL2ExchangeRateProviderCaller(p.rateProvider, p.ChainId().RpcClient())
	if err != nil {
		return
	}

	rateParameters, err := rateProviderCaller.GetRateParameters(&bind.CallOpts{Context: ctx}, p.asset.Address())
	if err != nil {
		return
	}
	p.rateOracle = rateParameters.RateOracle
	p.initialized.Store(true)
	return
}
