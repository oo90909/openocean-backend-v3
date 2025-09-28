package staking

import (
	"math/big"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var (
	Erc4626Abi        = abis.Get(staking.WoethABI)
	UniswapV2PoolAbi  = abis.Get(uniswap.UniswapV2PoolABI)
	ArberaDenTokenAbi = &arberaWeightedAbi
	TransferFee       = constants.BigOne
)
var zapUtilsAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "_tokenIn",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "_tokenOut",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "_amountIn",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_minAmountOut",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_deadline",
                "type": "uint256"
            }
        ],
        "name": "buyArbero",
        "outputs": [],
        "stateMutability": "nonpayable",
        "type": "function"
    },
	{
        "inputs": [
            {
                "internalType": "address",
                "name": "_tokenIn",
                "type": "address"
            },
            {
                "internalType": "address",
                "name": "_tokenOut",
                "type": "address"
            },
            {
                "internalType": "uint256",
                "name": "_amountIn",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_minAmountOut",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "_deadline",
                "type": "uint256"
            }
        ],
        "name": "sellArbero",
        "outputs": [],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

type ArberaZapFactory struct {
	protocol.BaseFactory

	LBGT     token.Token
	stLBGT   token.Token
	brLBGT   token.Token
	arBERO   token.Token
	brarBERO token.Token
	starBERO token.Token
	s        protocol.Protocol
	z        protocol.Protocol
}

func NewArberaZapFactory(ctx protocol.Context, name name.ProtocolName, zap, brPool common.Address, LBGT, stLBGT, brLBGT, arBERO, brarBERO, starBERO token.Token) protocol.Factory {
	f := &ArberaZapFactory{
		LBGT:     LBGT,
		stLBGT:   stLBGT,
		brLBGT:   brLBGT,
		arBERO:   arBERO,
		brarBERO: brarBERO,
		starBERO: starBERO,
	}
	f.EnsureBaseFactory(ctx, zap, name)
	f.z = f.createZapProtocol(zap, brPool, LBGT, stLBGT, brLBGT, arBERO, brarBERO, starBERO)
	f.s = f.createStakingProtocol(LBGT, stLBGT)
	return f
}

func (f *ArberaZapFactory) createZapProtocol(zap, brPool common.Address, LBGT, stLBGT, brLBGT, arBERO, brarBERO, starBERO token.Token) *arberaZapProtocol {
	p := &arberaZapProtocol{zap: zap, brPool: brPool, LBGT: LBGT, stLBGT: stLBGT,
		brLBGT: brLBGT, arBERO: arBERO, brarBERO: brarBERO, starBERO: starBERO}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{zap}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.Context().ChainId().BlocksInDuration(2 * time.Minute)
	p.EnsureBaseProtocol(f, zap)
	p.Abi = &zapUtilsAbi
	p.Flgs.Sendable = true
	return p
}

func (f *ArberaZapFactory) createStakingProtocol(asset, staking token.Token) *arberaLBGTStakingpProtocol {
	p := &arberaLBGTStakingpProtocol{asset: asset, staking: staking}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{staking.Address()}, nil)
	p.LogSubscriberConfig.PollingBlocks = f.Context().ChainId().BlocksInDuration(30 * time.Second)
	p.EnsureBaseProtocol(f, staking.Address())
	p.Abi = Erc4626Abi
	p.Flgs.Sendable = true
	p.Flgs.Recievable = true
	return p
}

func (f *ArberaZapFactory) IsLBGT(t token.Token) bool {
	return f.LBGT.Equals(t) || f.stLBGT.Equals(t) || f.brLBGT.Equals(t)
}

func (f *ArberaZapFactory) IsBERO(t token.Token) bool {
	return f.arBERO.Equals(t) || f.brarBERO.Equals(t) || f.starBERO.Equals(t)
}

func (f *ArberaZapFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.IsLBGT(from) && f.IsBERO(to)) || (f.IsLBGT(to) && f.IsBERO(from)) {
		return []protocol.Protocol{f.z}
	}
	if (f.LBGT.Equals(from) && f.stLBGT.Equals(to)) || (f.LBGT.Equals(to) && f.stLBGT.Equals(from)) {
		return []protocol.Protocol{f.s}
	}
	return nil
}

type arberaZapState struct {
	StLBGTState *arberaLBGTStakingState `json:"sls"`
	LBGTState   *arberaState            `json:"ls"`
	ArBEROState *arberaState            `json:"as"`
	BrReserve0  *big.Int                `json:"rsv0"`
	BrReserve1  *big.Int                `json:"rsv1"`
}

func (s *arberaZapState) v2SwapWtihFee(amount *big.Int, buyArbero bool) *big.Int {
	input := amount
	var output *big.Int
	if buyArbero {
		inReserve, outReserve := s.BrReserve1, s.BrReserve0
		if s.LBGTState.HasTransferTax {
			input = tax(TransferFee, input)
		}
		output = v2Swap(input, inReserve, outReserve)
		output = tax(s.ArBEROState.BuyFee, output)
	} else {
		inReserve, outReserve := s.BrReserve0, s.BrReserve1
		input = tax(s.ArBEROState.SellFee, input)
		output = v2Swap(input, inReserve, outReserve)
		if s.LBGTState.HasTransferTax {
			output = tax(TransferFee, output)
		}
	}
	return output
}

func v2Swap(input, inReserve, outReserve *big.Int) *big.Int {
	inAmountWithFee := new(big.Int).Mul(input, big.NewInt(997))                                     // input * (fd - fn)
	numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                                      // inAmountWithFee * out
	denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, big.NewInt(1000))) // inAmountWithFee + in * fd
	return new(big.Int).Div(numerator, denominator)
}

func tax(tax *big.Int, amount *big.Int) *big.Int {
	_fee := new(big.Int).Div(new(big.Int).Mul(amount, tax), DEN)
	if tax.Cmp(TransferFee) == 0 && _fee.Sign() == 0 && amount.Sign() > 0 {
		_fee = constants.BigOne
	}
	return new(big.Int).Sub(amount, _fee)
}

type arberaZapProtocol struct {
	protocol.BaseStatefulProtocol[arberaZapState]

	zap      common.Address
	brPool   common.Address
	LBGT     token.Token
	stLBGT   token.Token
	brLBGT   token.Token
	arBERO   token.Token
	brarBERO token.Token
	starBERO token.Token
}

func (p *arberaZapProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &arberaZapState{
		StLBGTState: &arberaLBGTStakingState{
			TotalSupply: raws[0].(*big.Int),
			TotalAssets: new(big.Int).Add(raws[1].(*big.Int), constants.BigOne),
		},
		LBGTState: &arberaState{
			TokenCurSupply: raws[2].(*big.Int),
			TotalSupply:    raws[3].(*big.Int),
			BondFee:        new(big.Int).SetUint64(uint64(raws[4].([]any)[1].(uint16))),
			DebondFee:      new(big.Int).SetUint64(uint64(raws[4].([]any)[2].(uint16))),
			BuyFee:         new(big.Int).SetUint64(uint64(raws[4].([]any)[3].(uint16))),
			SellFee:        new(big.Int).SetUint64(uint64(raws[4].([]any)[4].(uint16))),
			HasTransferTax: raws[5].([]any)[1].(bool),
		},
		ArBEROState: &arberaState{
			TokenCurSupply: raws[6].(*big.Int),
			TotalSupply:    raws[7].(*big.Int),
			BondFee:        new(big.Int).SetUint64(uint64(raws[8].([]any)[1].(uint16))),
			DebondFee:      new(big.Int).SetUint64(uint64(raws[8].([]any)[2].(uint16))),
			BuyFee:         new(big.Int).SetUint64(uint64(raws[8].([]any)[3].(uint16))),
			SellFee:        new(big.Int).SetUint64(uint64(raws[8].([]any)[4].(uint16))),
			HasTransferTax: raws[9].([]any)[1].(bool),
		},
		BrReserve0: raws[10].([]any)[0].(*big.Int),
		BrReserve1: raws[10].([]any)[1].(*big.Int),
	}
}

func (p *arberaZapProtocol) Calls() []*multicall.ContractCall {
	mc1 := multicall.NewContract(p.stLBGT.Address(), Erc4626Abi)
	mc2 := multicall.NewContract(p.brLBGT.Address(), ArberaDenTokenAbi)
	mc3 := multicall.NewContract(p.arBERO.Address(), abis.Erc20Abi)
	mc4 := multicall.NewContract(p.brarBERO.Address(), ArberaDenTokenAbi)
	mc5 := multicall.NewContract(p.brPool, UniswapV2PoolAbi)
	return []*multicall.ContractCall{
		mc1.Call("totalSupply"),
		mc1.Call("totalAssets"),
		mc1.Call("balanceOf", p.brLBGT.Address()),
		mc2.Call("totalSupply"),
		mc2.Call("fees"),
		mc2.Call("config"),
		mc3.Call("balanceOf", p.brarBERO.Address()),
		mc4.Call("totalSupply"),
		mc4.Call("fees"),
		mc4.Call("config"),
		mc5.Call("getReserves"),
	}
}

func (p *arberaZapProtocol) Supports(t token.Token) bool {
	return p.LBGT.Equals(t) || p.stLBGT.Equals(t) || p.brLBGT.Equals(t) || p.arBERO.Equals(t) || p.brarBERO.Equals(t) || p.starBERO.Equals(t)
}

func (p *arberaZapProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	var gas *big.Int
	if p.LBGT.Equals(from) || p.stLBGT.Equals(from) || p.brLBGT.Equals(from) {
		gas = big.NewInt(810_000)
	} else {
		gas = big.NewInt(390_000)
	}
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var amt *big.Int
		var output *big.Int
		if p.LBGT.Equals(from) || p.stLBGT.Equals(from) || p.brLBGT.Equals(from) {
			if p.LBGT.Equals(from) { // deposit + bond
				amt = state.StLBGTState.deposit(input)
				amt = state.LBGTState.bond(amt)
			} else if p.stLBGT.Equals(from) { // bond
				amt = state.LBGTState.bond(input)
			} else if p.brLBGT.Equals(from) {
				amt = input
			}
			amt = state.v2SwapWtihFee(amt, true)
			if p.brarBERO.Equals(to) {
				output = amt
			} else if p.arBERO.Equals(to) { // debond
				output = state.ArBEROState.debond(amt)
			} else if p.starBERO.Equals(to) { // debond + stake
				output = state.ArBEROState.debond(amt)
			}
		} else {
			if p.starBERO.Equals(from) { // unstake + bond
				amt = state.ArBEROState.bond(input)
			} else if p.arBERO.Equals(from) { // bond
				amt = state.ArBEROState.bond(input)
			} else if p.brarBERO.Equals(from) {
				amt = input
			}
			amt = state.v2SwapWtihFee(amt, false)
			if p.brLBGT.Equals(to) {
				output = amt
			} else if p.stLBGT.Equals(to) { // debond
				output = state.LBGTState.debond(amt)
			} else if p.LBGT.Equals(to) { // debond + redeem
				amt = state.LBGTState.debond(amt)
				output = state.StLBGTState.redeem(amt)
			}
		}
		return output, gas, nil
	}
}

func (p *arberaZapProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if p.LBGT.Equals(from) || p.stLBGT.Equals(from) || p.brLBGT.Equals(from) {
		data, _ = p.Abi.Pack("buyArbero", from.Address(), to.Address(), amount, constants.BigZero, constants.BigZero)
	} else {
		data, _ = p.Abi.Pack("sellArbero", from.Address(), to.Address(), amount, constants.BigZero, constants.BigZero)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 2*32)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

type arberaLBGTStakingState struct {
	TotalSupply *big.Int `json:"ts"`
	TotalAssets *big.Int `json:"ta"`
}

func (s *arberaLBGTStakingState) deposit(amount *big.Int) *big.Int {
	return new(big.Int).Div(new(big.Int).Mul(amount, s.TotalSupply), s.TotalAssets)
}

func (s *arberaLBGTStakingState) redeem(amount *big.Int) *big.Int {
	return new(big.Int).Div(new(big.Int).Mul(amount, s.TotalAssets), s.TotalSupply)
}

type arberaLBGTStakingpProtocol struct {
	protocol.BaseStatefulProtocol[arberaLBGTStakingState]

	asset   token.Token
	staking token.Token
}

func (p *arberaLBGTStakingpProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &arberaLBGTStakingState{
		TotalSupply: raws[0].(*big.Int),
		TotalAssets: new(big.Int).Add(raws[1].(*big.Int), constants.BigOne),
	}
}

func (p *arberaLBGTStakingpProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
	}
}

func (p *arberaLBGTStakingpProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.staking.Equals(t)
}

func (p *arberaLBGTStakingpProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if p.asset.Equals(from) {
			output = state.deposit(input)
		} else {
			output = state.redeem(input)
		}
		return output, gas, nil
	}
}

func (p *arberaLBGTStakingpProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	if p.asset.Equals(from) {
		data, _ := p.Abi.Pack("deposit", amount, receiver)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		data, _ := p.Abi.Pack("redeem", amount, receiver, b.Request.Caller)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	}
}
