package staking

import (
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
)

var gatewayAbi, _ = abi.JSON(strings.NewReader(`[
 	{
        "inputs": [
            {
                "internalType": "uint256",
                "name": "_aTokenIn",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_xTokenIn",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_minBaseToken",
                "type": "uint256"
            }
        ],
        "name": "redeem",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "_baseOut",
                "type": "uint256"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "redeemFeeATokenBP",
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
        "name": "redeemFeeXTokenBP",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var marketAbi, _ = abi.JSON(strings.NewReader(`[
    {
		"inputs": [],
		"name": "redeemPaused",
		"outputs": [
			{
				"internalType": "bool",
				"name": "",
				"type": "bool"
			}
			],
			"stateMutability": "view",
			"type": "function"
	},
	{
		"inputs": [],
		"name": "marketConfig",
		"outputs": [
			{
				"internalType": "uint64",
				"name": "stabilityRatio",
				"type": "uint64"
			},
			{
				"internalType": "uint64",
				"name": "liquidationRatio",
				"type": "uint64"
			},
			{
				"internalType": "uint64",
				"name": "selfLiquidationRatio",
				"type": "uint64"
			},
			{
				"internalType": "uint64",
				"name": "recapRatio",
				"type": "uint64"
			}
			],
			"stateMutability": "view",
			"type": "function"
	},
	{
        "inputs": [],
        "name": "aTokenRedeemFeeRatio",
        "outputs": [
            {
                "internalType": "uint128",
                "name": "defaultFeeRatio",
                "type": "uint128"
            },
            {
                "internalType": "int128",
                "name": "extraFeeRatio",
                "type": "int128"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "xTokenRedeemFeeRatio",
        "outputs": [
            {
                "internalType": "uint128",
                "name": "defaultFeeRatio",
                "type": "uint128"
            },
            {
                "internalType": "int128",
                "name": "extraFeeRatio",
                "type": "int128"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "xTokenRedeemInSystemStabilityModePaused",
        "outputs": [
            {
                "internalType": "bool",
                "name": "",
                "type": "bool"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var wsavaxAbi, _ = abi.JSON(strings.NewReader(`[
	{
		"inputs": [],
		"name": "lastPrice",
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
        "inputs": [
            {
                "internalType": "address",
                "name": "account",
                "type": "address"
            }
        ],
        "name": "balanceOf",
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
    }
]`))

var treasuryAbi, _ = abi.JSON(strings.NewReader(`[
	{
        "inputs": [],
        "name": "getCurrentNav",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "_baseNav",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_aNav",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_xNav",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    },
	{
        "inputs": [],
        "name": "collateralRatio",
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
        "name": "rateProvider",
        "outputs": [
            {
                "internalType": "address",
                "name": "",
                "type": "address"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var rateAbi, _ = abi.JSON(strings.NewReader(`[
	{
        "inputs": [],
        "name": "getRate",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var (
	SAVAX_PRECISION     = constants.U256Pows[18]
	BPS                 = constants.U256Pows[4]
	MAX_UNDERLYING      = constants.U256Pows[27]
	MAX_UINT256         = constants.MaxU256
	TOTAL_BITS          = new(uint256.Int).Sub(MAX_UINT256, new(uint256.Int).Mod(MAX_UINT256, MAX_UNDERLYING))
	BITS_PER_UNDERLYING = new(uint256.Int).Div(TOTAL_BITS, MAX_UNDERLYING)
)

type SAvaxProtocolFactory struct {
	protocol.BaseFactory

	aToken token.Token
	xToken token.Token
	sAVAX  token.Token
	p      protocol.Protocol
}

func NewSAvaxProtocolFactory(ctx protocol.Context, name name.ProtocolName, gateway, market, treasury common.Address, aToken, xToken, sAVAX, wsAVAX token.Token) protocol.Factory {
	f := &SAvaxProtocolFactory{aToken: aToken, xToken: xToken, sAVAX: sAVAX}
	f.EnsureBaseFactory(ctx, gateway, name)
	p := &sAvaxProtocol{market: market, treasury: treasury, rateProvider: constants.ZeroAddress, aToken: aToken, xToken: xToken, sAVAX: sAVAX, wsAVAX: wsAVAX}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{gateway}, nil)
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(10 * time.Second)
	p.EnsureBaseProtocol(f, gateway)
	p.Abi = &gatewayAbi
	p.Flgs.Sendable = true
	f.p = p

	return f
}

func (f *SAvaxProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.aToken.Equals(from) && f.sAVAX.Equals(to) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

type sAvaxState struct {
	Invalid                                 bool     `json:"inv,omitempty"`
	RedeemFeeATokenBP                       *big.Int `json:"rfabp"`
	RedeemFeeXTokenBP                       *big.Int `json:"rfxbp"`
	SAVAXBalance                            *big.Int `json:"sab"`
	RedeemPaused                            bool     `json:"rp"`
	StabilityRatio                          *big.Int `json:"sr"`
	ADefaultFeeRatio                        *big.Int `json:"adfr"`
	AExtraFeeRatio                          *big.Int `json:"aefr"`
	XDefaultFeeRatio                        *big.Int `json:"xdfr"`
	XExtraFeeRatio                          *big.Int `json:"xefr"`
	XTokenRedeemInSystemStabilityModePaused bool     `json:"xtri"`
	LastPrice                               *big.Int `json:"lp"`
	WSAVAXMarketBalance                     *big.Int `json:"wsamb"`
	WSAVAXTreasuryBalance                   *big.Int `json:"wsatb"`
	StateBaseSupply                         *big.Int `json:"sbs"`
	StateFSupply                            *big.Int `json:"sfs"`
	StateXSupply                            *big.Int `json:"sxs"`
	StateBaseNav                            *big.Int `json:"sbn"`
	StateXNav                               *big.Int `json:"sxn"`
	CollateralRatio                         *big.Int `json:"cr"`
	Rate                                    *big.Int `json:"r"`
}

func (s *sAvaxState) redeem(isAToken bool, inAmount *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()
	if s.RedeemPaused || s.Invalid {
		return constants.BigZero
	}

	amount := uint256.MustFromBig(inAmount)
	feeRatio := new(uint256.Int)
	if isAToken {
		_, maxaTokenInBeforeSystemStabilityMode := s.maxRedeemableToken(isAToken)
		feeRatio = s.computeTokenRedeemFeeRatio(isAToken, amount, maxaTokenInBeforeSystemStabilityMode)
	} else {
		_, maxXTokenInBeforeSystemStabilityMode := s.maxRedeemableToken(isAToken)
		if s.XTokenRedeemInSystemStabilityModePaused {
			stabilityRatio := uint256.MustFromBig(s.StabilityRatio)
			collateralRatio := uint256.MustFromBig(s.CollateralRatio)
			if !collateralRatio.Gt(stabilityRatio) {
				panic("xToken redeem paused")
			}
			if amount.Gt(maxXTokenInBeforeSystemStabilityMode) {
				amount = maxXTokenInBeforeSystemStabilityMode
			}
		}
		feeRatio = s.computeTokenRedeemFeeRatio(isAToken, amount, maxXTokenInBeforeSystemStabilityMode)
	}

	baseNav := uint256.MustFromBig(s.StateBaseNav)
	fSupply := uint256.MustFromBig(s.StateFSupply)
	xSupply := uint256.MustFromBig(s.StateXSupply)
	baseSupply := uint256.MustFromBig(s.StateBaseSupply)
	xVal := new(uint256.Int).Mul(baseSupply, baseNav)
	xVal = new(uint256.Int).Sub(xVal, new(uint256.Int).Mul(fSupply, SAVAX_PRECISION))

	baseOut := new(uint256.Int)
	aTokenIn := constants.U256Zero
	xTokenIn := constants.U256Zero
	if isAToken {
		aTokenIn = amount
	} else {
		xTokenIn = amount
	}
	if xSupply.Eq(constants.U256Zero) {
		baseOut = new(uint256.Int).Div(new(uint256.Int).Mul(aTokenIn, SAVAX_PRECISION), baseNav)
	} else {
		baseOut = new(uint256.Int).Mul(aTokenIn, SAVAX_PRECISION)
		tmp := new(uint256.Int).Mul(xTokenIn, xVal)
		tmp = new(uint256.Int).Div(tmp, xSupply)
		baseOut = new(uint256.Int).Add(baseOut, tmp)
		baseOut = new(uint256.Int).Div(baseOut, baseNav)
	}
	if baseSupply.Cmp(baseOut) < 0 {
		return constants.BigZero
	}

	rate := uint256.MustFromBig(s.Rate)
	treasuyBalance := uint256.MustFromBig(s.WSAVAXTreasuryBalance)
	transferBaseOut := new(uint256.Int).Div(new(uint256.Int).Mul(baseOut, SAVAX_PRECISION), rate)
	if transferBaseOut.Gt(treasuyBalance) {
		return constants.BigZero
	}

	balance := uint256.MustFromBig(s.WSAVAXMarketBalance)
	balance = new(uint256.Int).Add(balance, transferBaseOut)
	if balance.Lt(baseOut) {
		baseOut = balance
	}
	fee := new(uint256.Int).Div(new(uint256.Int).Mul(baseOut, feeRatio), SAVAX_PRECISION)
	baseOut = new(uint256.Int).Sub(baseOut, fee)

	sAvaxAmt := s.burnTo(baseOut)
	baseOutWithFee, _ := s.applyRedeemFee(isAToken, sAvaxAmt)
	return baseOutWithFee.ToBig()
}

func (s *sAvaxState) computeTokenRedeemFeeRatio(isAToken bool, amountIn, maxInBeforeSystemStabilityMode *uint256.Int) *uint256.Int {
	feeRatio0 := new(uint256.Int)
	feeRatio1 := new(uint256.Int)
	if isAToken {
		defaultFeeRatio := uint256.MustFromBig(s.ADefaultFeeRatio)
		extraFeeRatio := uint256.MustFromBig(s.AExtraFeeRatio)
		feeRatio0 = new(uint256.Int).Add(defaultFeeRatio, extraFeeRatio)
		feeRatio1 = defaultFeeRatio
	} else {
		defaultFeeRatio := uint256.MustFromBig(s.XDefaultFeeRatio)
		extraFeeRatio := uint256.MustFromBig(s.XExtraFeeRatio)
		feeRatio0 = defaultFeeRatio
		feeRatio1 = new(uint256.Int).Add(defaultFeeRatio, extraFeeRatio)
	}

	if amountIn.Cmp(maxInBeforeSystemStabilityMode) <= 0 {
		return feeRatio0
	}
	fee := new(uint256.Int).Mul(maxInBeforeSystemStabilityMode, feeRatio0)
	feeTmp := new(uint256.Int).Sub(amountIn, maxInBeforeSystemStabilityMode)
	feeTmp = new(uint256.Int).Mul(feeTmp, feeRatio1)
	fee = new(uint256.Int).Add(fee, feeTmp)
	return new(uint256.Int).Div(fee, amountIn)
}

func (s *sAvaxState) maxRedeemableToken(isAToken bool) (*uint256.Int, *uint256.Int) {
	newCollateralRatio := uint256.MustFromBig(s.StabilityRatio)
	if newCollateralRatio.Cmp(SAVAX_PRECISION) <= 0 {
		panic("collateral ratio too small")
	}
	baseSupply := uint256.MustFromBig(s.StateBaseSupply)
	baseNav := uint256.MustFromBig(s.StateBaseNav)
	fSupply := uint256.MustFromBig(s.StateFSupply)
	xNav := uint256.MustFromBig(s.StateXNav)

	baseVal := new(uint256.Int).Mul(new(uint256.Int).Mul(baseSupply, baseNav), SAVAX_PRECISION)
	fVal := new(uint256.Int).Mul(new(uint256.Int).Mul(newCollateralRatio, fSupply), SAVAX_PRECISION)
	if isAToken && fVal.Gt(baseVal) {
		delta := new(uint256.Int).Sub(fVal, baseVal)
		newCollateralRatio := new(uint256.Int).Sub(newCollateralRatio, SAVAX_PRECISION)
		maxaTokenRedeemable := new(uint256.Int).Div(delta, new(uint256.Int).Mul(newCollateralRatio, SAVAX_PRECISION))
		maxBaseOut := new(uint256.Int).Div(delta, new(uint256.Int).Mul(newCollateralRatio, baseNav))
		return maxBaseOut, maxaTokenRedeemable
	} else if !isAToken && baseVal.Gt(fVal) {
		delta := new(uint256.Int).Sub(baseVal, fVal)
		maxXTokenRedeemable := new(uint256.Int).Div(delta, new(uint256.Int).Mul(xNav, SAVAX_PRECISION))
		maxBaseOut := new(uint256.Int).Div(delta, new(uint256.Int).Mul(baseNav, SAVAX_PRECISION))
		return maxBaseOut, maxXTokenRedeemable
	}
	return constants.U256Zero, constants.U256Zero
}

func (s *sAvaxState) burnTo(amount *uint256.Int) *uint256.Int {
	balance := uint256.MustFromBig(s.SAVAXBalance)
	price := uint256.MustFromBig(s.LastPrice)
	priceBits := new(uint256.Int).Mul(BITS_PER_UNDERLYING, constants.U256Pows[18])
	bitsPerToken := new(uint256.Int).Div(priceBits, price)
	bits := new(uint256.Int).Mul(amount, bitsPerToken)
	uAmount := new(uint256.Int).Div(bits, BITS_PER_UNDERLYING)
	if uAmount.Cmp(balance) <= 0 {
		return uAmount
	}
	return constants.U256Zero
}

func (s *sAvaxState) applyRedeemFee(isAToken bool, amount *uint256.Int) (*uint256.Int, *uint256.Int) {
	if isAToken {
		return applyFee(amount, uint256.MustFromBig(s.RedeemFeeATokenBP))
	}
	return applyFee(amount, uint256.MustFromBig(s.RedeemFeeXTokenBP))
}

func applyFee(amount *uint256.Int, feeBP *uint256.Int) (*uint256.Int, *uint256.Int) {
	fee := new(uint256.Int).Mul(amount, feeBP)
	fee = new(uint256.Int).Div(fee, BPS)
	return new(uint256.Int).Sub(amount, fee), fee
}

type sAvaxProtocol struct {
	protocol.BaseStatefulProtocol[sAvaxState]

	market       common.Address
	treasury     common.Address
	rateProvider common.Address
	aToken       token.Token
	xToken       token.Token
	sAVAX        token.Token
	wsAVAX       token.Token
}

func (p *sAvaxProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &sAvaxState{
		RedeemFeeATokenBP:                       raws[0].(*big.Int),
		RedeemFeeXTokenBP:                       raws[1].(*big.Int),
		SAVAXBalance:                            raws[2].(*big.Int),
		RedeemPaused:                            raws[3].(bool),
		StabilityRatio:                          new(big.Int).SetUint64(raws[4].([]any)[0].(uint64)),
		ADefaultFeeRatio:                        raws[5].([]any)[0].(*big.Int),
		AExtraFeeRatio:                          raws[5].([]any)[1].(*big.Int),
		XDefaultFeeRatio:                        raws[6].([]any)[0].(*big.Int),
		XExtraFeeRatio:                          raws[6].([]any)[1].(*big.Int),
		XTokenRedeemInSystemStabilityModePaused: raws[7].(bool),
		LastPrice:                               raws[8].(*big.Int),
		WSAVAXMarketBalance:                     raws[9].(*big.Int),
		WSAVAXTreasuryBalance:                   raws[10].(*big.Int),
		StateBaseSupply:                         raws[11].(*big.Int),
		StateFSupply:                            raws[12].(*big.Int),
		StateXSupply:                            raws[13].(*big.Int),
		StateBaseNav:                            raws[14].([]any)[0].(*big.Int),
		StateXNav:                               raws[14].([]any)[2].(*big.Int),
		CollateralRatio:                         raws[15].(*big.Int),
		Rate:                                    constants.BigPows[18],
	}
	if p.rateProvider != constants.ZeroAddress {
		s.Rate = raws[17].(*big.Int)
	}
	rateProvider := raws[16].(common.Address)
	if p.rateProvider != rateProvider {
		p.rateProvider = rateProvider
		s.Invalid = true
	}
	return s
}

func (p *sAvaxProtocol) Calls() []*multicall.ContractCall {
	gateway := multicall.NewContract(p.Address(), &gatewayAbi)
	wsavax := multicall.NewContract(p.wsAVAX.Address(), &wsavaxAbi)
	savax := multicall.NewContract(p.sAVAX.Address(), abis.Erc20Abi)
	market := multicall.NewContract(p.market, &marketAbi)
	aToken := multicall.NewContract(p.aToken.Address(), abis.Erc20Abi)
	xToken := multicall.NewContract(p.xToken.Address(), abis.Erc20Abi)
	treasury := multicall.NewContract(p.treasury, &treasuryAbi)
	calls := []*multicall.ContractCall{
		gateway.Call("redeemFeeATokenBP"),
		gateway.Call("redeemFeeXTokenBP"),
		savax.Call("balanceOf", p.wsAVAX.Address()),
		market.Call("redeemPaused"),
		market.Call("marketConfig"),
		market.Call("aTokenRedeemFeeRatio"),
		market.Call("xTokenRedeemFeeRatio"),
		market.Call("xTokenRedeemInSystemStabilityModePaused"),
		wsavax.Call("lastPrice"),
		wsavax.Call("balanceOf", p.market),
		wsavax.Call("balanceOf", p.treasury),
		wsavax.Call("totalSupply"),
		aToken.Call("totalSupply"),
		xToken.Call("totalSupply"),
		treasury.Call("getCurrentNav"),
		treasury.Call("collateralRatio"),
		treasury.Call("rateProvider"),
	}
	if p.rateProvider != constants.ZeroAddress {
		rateProvider := multicall.NewContract(p.rateProvider, &rateAbi)
		return append(calls, rateProvider.Call("getRate"))
	}
	return calls
}

func (p *sAvaxProtocol) Supports(t token.Token) bool {
	return p.aToken.Equals(t) || p.xToken.Equals(t) || p.sAVAX.Equals(t)
}

func (p *sAvaxProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Invalid {
		return nil
	}
	gas := big.NewInt(450_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := constants.BigZero
		if p.aToken.Equals(from) && p.sAVAX.Equals(to) {
			output = state.redeem(true, input)
		}
		return output, gas, nil
	}
}

func (p *sAvaxProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	var bias *big.Int
	if p.aToken.Equals(from) {
		data, _ = p.Abi.Pack("redeem", amount, constants.BigZero, constants.BigZero)
		bias = big.NewInt(4)
	} else {
		data, _ = p.Abi.Pack("redeem", constants.BigZero, amount, constants.BigZero)
		bias = big.NewInt(4 + 32)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
