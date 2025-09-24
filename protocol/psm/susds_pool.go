package psm

import (
	"math/big"
	"time"

	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common/math"
)

var RAY = constants.BigPows[27]

type susdsState struct {
	Chi         *big.Int `json:"chi"`
	Rho         int      `json:"rho"`
	Ssr         *big.Int `json:"ssr"`
	TotalSupply *big.Int `json:"ts"`
	TotalAssets *big.Int `json:"ta"`
}

type susdsProtocol struct {
	protocol.BaseStatefulProtocol[susdsState]

	usds  token.Token
	susds token.Token
}

func (p *susdsProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &susdsState{
		Chi:         raws[0].(*big.Int),
		Rho:         int(raws[1].(uint64)),
		Ssr:         raws[2].(*big.Int),
		TotalSupply: raws[3].(*big.Int),
		TotalAssets: raws[4].(*big.Int),
	}
}

func (p *susdsProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("chi"),
		mc.Call("rho"),
		mc.Call("ssr"),
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
	}
}

func (p *susdsProtocol) Supports(t token.Token) bool {
	return p.usds.Equals(t) || p.susds.Equals(t)
}

func (p *susdsProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(140_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.usds) {
			output = input.Mul(input, RAY).Quo(input, state.drip())
			if state.TotalSupply != nil && output.Cmp(state.TotalSupply) > 0 {
				output = constants.BigZero
			}
		} else {
			output = _divup(input.Mul(input, RAY), state.drip())
			if state.TotalAssets != nil && output.Cmp(state.TotalAssets) > 0 {
				output = constants.BigZero
			}
		}
		return output, gas, nil
	}
}

func (p *susdsProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	var data []byte
	if from.Equals(p.usds) {
		data, _ = p.Abi.Pack("deposit", amount, receiver)
	} else {
		data, _ = p.Abi.Pack("withdraw", amount, receiver, receiver)
	}
	call := b.BuildCallWithTarget(data, p.Address())

	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (s *susdsState) drip() *big.Int {
	chi_ := s.Chi
	rho_ := big.NewInt(int64(s.Rho))
	var nChi *big.Int
	ts := big.NewInt(time.Now().Unix())
	if ts.Cmp(rho_) > 0 {
		rpow := rpow(s.Ssr, ts.Sub(ts, rho_), RAY)
		nChi = rpow.Mul(rpow, chi_).Quo(rpow, RAY)
	} else {
		nChi = chi_
	}
	return nChi
}

func rpow(x, n, base *big.Int) (z *big.Int) {
	z = new(big.Int)
	if x.Sign() == 0 {
		if n.Sign() == 0 {
			z.Set(base)
		}
	} else {
		half, mod := new(big.Int).QuoRem(n, constants.BigTwo, new(big.Int))
		if mod.Sign() == 0 {
			z.Set(base)
		} else {
			z.Set(x)
		}
		for n := new(big.Int).Quo(n, constants.BigTwo); n.Sign() > 0; n = n.Quo(n, constants.BigTwo) {
			xx := new(big.Int).Mul(x, x)
			xx = xx.Add(xx, half)
			if xx.Cmp(math.MaxBig256) > 0 {
				panic("rpow: overflow")
			}
			x = xx.Quo(xx, base)
			if new(big.Int).Mod(n, constants.BigTwo).Int64() != 0 {
				zx := new(big.Int).Mul(z, x)
				zx = zx.Add(zx, half)
				if zx.Cmp(math.MaxBig256) > 0 {
					panic("rpow: overflow")
				}
				z = z.Quo(zx, base)
			}
		}
	}
	return
}

func _divup(x, y *big.Int) (z *big.Int) {
	z = constants.BigZero
	if x.Sign() != 0 {
		z = x.Sub(x, constants.BigOne).Quo(x, y).Add(x, constants.BigOne)
	}
	return z
}
