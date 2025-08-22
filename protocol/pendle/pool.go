package pendle

import (
	"math/big"
	"strings"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/pendle"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var ptAbi, _ = abi.JSON(strings.NewReader(`[{
        "inputs": [],
        "name": "pyIndexStored",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }]`))
var syAbi, _ = abi.JSON(strings.NewReader(`[{
        "inputs": [],
        "name": "exchangeRate",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "",
                "type": "uint256"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }]`))

type pendleProtocol struct {
	protocol.BaseStatefulProtocol[pendleState]

	base token.Token
	pt   token.Token
	yt   token.Token
	sy   token.Token
}

func (p *pendleProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := new(pendle.MarketState)
	s := &pendleState{
		State:        fromPendleState(abi.ConvertType(raws[0], state).(*pendle.MarketState)),
		Index:        raws[1].(*big.Int),
		ExchangeRate: raws[2].(*big.Int),
		IsExpired:    raws[3].(bool),
	}
	return s
}

func (p *pendleProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	yt := multicall.NewContract(p.yt.Address(), &ptAbi)
	sy := multicall.NewContract(p.sy.Address(), &syAbi)
	return []*multicall.ContractCall{
		mc.Call("readState", p.Address()),
		yt.Call("pyIndexStored"),
		sy.Call("exchangeRate"),
		mc.Call("isExpired"),
	}
}

func (p *pendleProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.pt.Equals(t)
}

func (p *pendleProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	baseIn := from.Equals(p.base)
	var gasUsed uint64
	if baseIn {
		gasUsed = 500_000
	} else {
		gasUsed = 220_000
	}

	gas := gasstation.GetOrDefault(p, gasUsed)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(baseIn, input), gas, nil
	}
}

func (p *pendleProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()
	receiver := b.Receiver()

	var data []byte
	bias := big.NewInt(4 + 32*2)
	if from.Equals(p.base) {
		bias = big.NewInt(4 + 32*11)
		data, _ = routerAbi.Pack("swapExactTokenForPt",
			receiver,
			p.Address(),
			constants.BigZero,
			pendle.ApproxParams{
				GuessMin:      constants.BigZero,
				GuessMax:      abi.MaxUint256,
				GuessOffchain: constants.BigZero,
				MaxIteration:  big.NewInt(256),
				Eps:           FOURPOW,
			},
			pendle.TokenInput{
				TokenIn:     from.Address(),
				NetTokenIn:  amount,
				TokenMintSy: from.Address(),
				PendleSwap:  constants.ZeroAddress,
				SwapData: pendle.SwapData{
					SwapType:    0,
					ExtRouter:   constants.ZeroAddress,
					ExtCalldata: []byte{},
					NeedScale:   false,
				},
			},
			pendle.LimitOrderData{
				LimitRouter:   constants.ZeroAddress,
				EpsSkipMarket: constants.BigZero,
			},
		)
	} else {
		data, _ = routerAbi.Pack("swapExactPtForToken",
			receiver,
			p.Address(),
			amount,
			pendle.TokenOutput{
				TokenOut:      to.Address(),
				MinTokenOut:   constants.BigZero,
				TokenRedeemSy: to.Address(),
				PendleSwap:    constants.ZeroAddress,
				SwapData: pendle.SwapData{
					SwapType:    0,
					ExtRouter:   constants.ZeroAddress,
					ExtCalldata: []byte{},
					NeedScale:   false,
				},
			},
			pendle.LimitOrderData{
				LimitRouter:   constants.ZeroAddress,
				EpsSkipMarket: constants.BigZero,
			},
		)
	}

	call := b.BuildCallWithTarget(data, p.Factory().(*PendleProtocolFactory).router)

	approve, approveBias := b.SafeApproveCall(from, p.Factory().(*PendleProtocolFactory).router, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}
