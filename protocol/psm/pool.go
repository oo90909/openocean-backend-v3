package psm

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type gemJoinState struct {
	SellFee     *big.Int `json:"sf"`
	BuyFee      *big.Int `json:"bf"`
	GemBalance  *big.Int `json:"bal"`
	GemDecimals uint8    `json:"dec"`
}

func (s *gemJoinState) sell(input *big.Int) *big.Int {
	input = new(big.Int).Mul(input, constants.BigPows[18-s.GemDecimals])
	fee := new(big.Int).Mul(input, s.SellFee)
	return fee.Div(fee, constants.BigPows[18]).Sub(input, fee)
}

func (s *gemJoinState) buy(input *big.Int) *big.Int {
	wad := constants.BigPows[18]
	output := new(big.Int).Div(input, constants.BigPows[18-s.GemDecimals])
	output = output.Mul(output, wad).Div(output, new(big.Int).Add(wad, s.BuyFee))
	if output.Cmp(s.GemBalance) > 0 {
		return output.SetUint64(0)
	}
	return output
}

type gemJoinProtocol struct {
	protocol.BaseStatefulProtocol[gemJoinState]

	psm common.Address
	gem token.Token
}

func (p *gemJoinProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &gemJoinState{
		SellFee:     raws[0].(*big.Int),
		BuyFee:      raws[1].(*big.Int),
		GemBalance:  raws[2].(*big.Int),
		GemDecimals: p.gem.Decimals(),
	}
}

func (p *gemJoinProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.psm, p.Abi)
	return []*multicall.ContractCall{
		mc.Call("tin"),
		mc.Call("tout"),
		multicall.NewContract(p.gem.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *gemJoinProtocol) Supports(t token.Token) bool {
	return p.gem.Equals(t) || p.Factory().(*PsmProtocolFactory).dai.Equals(t)
}

func (p *gemJoinProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	var gas *big.Int
	if from.Equals(p.gem) {
		gas = big.NewInt(190_000)
	} else {
		gas = big.NewInt(200_000)
	}

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.gem) {
			output = state.sell(input)
		} else {
			output = state.buy(input)
		}
		return output, gas, nil
	}
}

func (p *gemJoinProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	var call openocean.IOpenOceanCallerCallDescription
	var spender common.Address
	if from.Equals(p.gem) {
		data, _ := p.Abi.Pack("sellGem", receiver, amount)
		call = b.BuildCallWithTarget(data, p.psm)
		spender = p.Address()
	} else {
		state := p.StaleState()
		data, _ := abis.CallerAbi.Pack("buyGemByDaiAmount", receiver, amount, p.psm, big.NewInt(int64(p.gem.Decimals())), state.BuyFee)
		call = b.BuildCall(data)
		spender = p.psm
	}
	bias := big.NewInt(4 + 32)
	approve, approveBias := b.SafeApproveCall(from, spender, amount)

	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *gemJoinProtocol) processLog(s *gemJoinState, log *types.Log, header *types.Header) (*gemJoinState, error) {
	if log.Address == p.gem.Address() {
		// token transfer logs
		if ok, from, to := state.UnpackTokenTransfer(log); ok {
			transfer := new(erc20.ERC20Transfer)
			if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
				return nil, err
			}
			if from == p.Address() {
				return &gemJoinState{
					SellFee:     s.SellFee,
					BuyFee:      s.BuyFee,
					GemBalance:  new(big.Int).Sub(s.GemBalance, transfer.Value),
					GemDecimals: s.GemDecimals,
				}, nil
			} else if to == p.Address() {
				return &gemJoinState{
					SellFee:     s.SellFee,
					BuyFee:      s.BuyFee,
					GemBalance:  new(big.Int).Add(s.GemBalance, transfer.Value),
					GemDecimals: s.GemDecimals,
				}, nil
			}
		}
		return nil, nil
	}

	return nil, nil
}
