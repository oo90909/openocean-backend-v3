package curve

import (
	"math/big"
	goslices "slices"
	"strings"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var (
	v2MetaExecutorAbi, _ = abi.JSON(strings.NewReader(`[
        {
            "stateMutability": "nonpayable",
            "type": "function",
            "name": "exchange_underlying",
            "inputs": [
                {
                    "name": "i",
                    "type": "uint256"
                },
                {
                    "name": "j",
                    "type": "uint256"
                },
                {
                    "name": "_dx",
                    "type": "uint256"
                },
                {
                    "name": "_min_dy",
                    "type": "uint256"
                }
            ],
            "outputs": [
                {
                    "name": "",
                    "type": "uint256"
                }
            ]
        }
    ]`))
)

type curveV2MetaProtocol struct {
	curveV2Protocol

	backend    protocol.Protocol
	base       *curveV1Protocol
	baseIndex  int
	metaTokens []token.Token
}

func (p *curveV2MetaProtocol) Backends() []protocol.Protocol {
	return []protocol.Protocol{p.backend}
}

func (p *curveV2MetaProtocol) NormalizeState(raw any, blockNumber uint64) any {
	s := p.curveV2Protocol.NormalizeState(raw, blockNumber).(*curveV2State)
	s.Constants.BaseIndex = p.baseIndex
	return s
}

func (p *curveV2MetaProtocol) Supports(t token.Token) bool {
	return goslices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *curveV2MetaProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	base := p.base.State(blockNumber)
	state := p.State(blockNumber)
	if base == nil || state == nil || state.Killed {
		return nil
	}

	i := goslices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(from) })
	j := goslices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(to) })
	var gas *big.Int
	if p.config.Gas > 0 {
		gas = new(big.Int).SetUint64(p.config.Gas)
	} else {
		gas = big.NewInt(140_000) // TODO gas price
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.getDyUnderlying(base, i, j, input), gas, nil
	}
}

func (p *curveV2MetaProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	i := goslices.IndexFunc(p.metaTokens, func(t token.Token) bool { return t.Equals(from) })
	j := goslices.IndexFunc(p.metaTokens, func(t token.Token) bool { return t.Equals(to) })

	if p.config.MetaExecutor != constants.ZeroAddress {
		data, _ := v2MetaExecutorAbi.Pack("exchange_underlying", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)
		call := b.BuildCallWithTarget(data, p.config.MetaExecutor)
		bias := big.NewInt(4 + 32 + 32)
		approve, approveBias := b.SafeApproveCall(from, p.config.MetaExecutor, amount)

		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	} else {
		iBase, jBase, iMeta, jMeta := indices(i, j, p.baseIndex, len(p.base.tokens))
		fromMeta, toMeta := true, true
		if iMeta < 0 {
			iMeta = p.baseIndex
			fromMeta = false
		}
		if jMeta < 0 {
			jMeta = p.baseIndex
			toMeta = false
		}

		exchangeAmount := constants.BigOne
		if fromMeta {
			exchangeAmount = amount
		}
		data, _ := p.Abi.Pack("exchange", big.NewInt(int64(iMeta)), big.NewInt(int64(jMeta)), exchangeAmount, constants.BigZero)
		call := b.BuildCallWithTarget(data, p.Address())
		bias := big.NewInt(4 + 32 + 32)

		spender := p.base.Address()
		if fromMeta {
			spender = p.Address()
		}
		approve, approveBias := b.SafeApproveCall(from, spender, amount)

		if fromMeta && toMeta {
			// meta to meta
			if b.FirstInRoute {
				b.Append(approve, call)
			} else {
				b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
			}
		}

		spender = p.Address()
		if fromMeta {
			spender = p.base.Address()
		}
		baseApprove, baseApproveBias := b.SafeApproveCall(p.tokens[p.baseIndex], spender, constants.BigOne)

		var baseBias *big.Int
		if fromMeta {
			data, _ = p.base.Abi.Pack("remove_liquidity_one_coin", constants.BigOne, big.NewInt(int64(jBase)), constants.BigZero)
			baseBias = big.NewInt(4)
		} else {
			amounts := make([]*big.Int, len(p.base.tokens))
			for i := range amounts {
				if i == iBase {
					amounts[i] = amount
				} else {
					amounts[i] = constants.BigZero
				}
			}
			switch len(amounts) {
			case 2:
				var v [2]*big.Int
				copy(v[:], amounts)
				data, _ = p.base.Abi.Pack("add_liquidity", v, constants.BigZero)
			case 3:
				var v [3]*big.Int
				copy(v[:], amounts)
				data, _ = p.base.Abi.Pack("add_liquidity0", v, constants.BigZero)
			case 4:
				var v [4]*big.Int
				copy(v[:], amounts)
				data, _ = p.base.Abi.Pack("add_liquidity1", v, constants.BigZero)
			}
			baseBias = big.NewInt(int64(4 + iBase*32))
		}
		baseCall := b.BuildCallWithTarget(data, p.base.Address())

		if fromMeta {
			if b.FirstInRoute {
				b.Append(approve, call)
			} else {
				b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
			}
			b.MultiDistributionCallWith(p.tokens[p.baseIndex], []openocean.IOpenOceanCallerCallDescription{baseApprove, baseCall}, []*big.Int{baseApproveBias, baseBias}, trade.CallDistributionAll)
		} else {
			if b.FirstInRoute {
				b.Append(approve, baseCall)
			} else {
				b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, baseCall}, []*big.Int{approveBias, baseBias})
			}
			b.MultiDistributionCallWith(p.tokens[p.baseIndex], []openocean.IOpenOceanCallerCallDescription{baseApprove, call}, []*big.Int{baseApproveBias, bias}, trade.CallDistributionAll)
		}
	}
}

func (p *curveV2MetaProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.curveV2Protocol.UnmarshalStateInRedis(value)
	if state != nil {
		s := state.(*curveV2State)
		s.Constants.BaseIndex = p.baseIndex
	}
	return state, blockNumber, err
}
