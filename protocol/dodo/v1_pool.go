package dodo

import (
	"math/big"
	goslices "slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/dodo"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type dodoV1Protocol struct {
	protocol.BaseStatefulProtocol[v1State]

	base   token.Token
	quote  token.Token
	oracle common.Address

	// this will only be accessed in processLog(), so no lock is required
	lastTransfer *erc20.ERC20Transfer
}

func (p *dodoV1Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &v1State{
		B0:          raws[0].(*big.Int),
		Q0:          raws[1].(*big.Int),
		B:           raws[2].(*big.Int),
		Q:           raws[3].(*big.Int),
		RStatus:     raws[4].(uint8),
		OraclePrice: raws[5].(*big.Int),
		K:           raws[6].(*big.Int),
		LpFeeRate:   raws[7].(*big.Int),
		MtFeeRate:   raws[8].(*big.Int),
	}
}

func (p *dodoV1Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("_TARGET_BASE_TOKEN_AMOUNT_"),
		mc.Call("_TARGET_QUOTE_TOKEN_AMOUNT_"),
		mc.Call("_BASE_BALANCE_"),
		mc.Call("_QUOTE_BALANCE_"),
		mc.Call("_R_STATUS_"),
		mc.Call("getOraclePrice"),
		mc.Call("_K_"),
		mc.Call("_LP_FEE_RATE_"),
		mc.Call("_MT_FEE_RATE_"),
	}
}

func (p *dodoV1Protocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *dodoV1Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if from.Equals(p.quote) {
		if slices.Some(args.Prev, func(_ int, e protocol.Protocol) bool {
			return !e.Flags().Slipless
		}) {
			return nil
		}
	}
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.base) {
			output, _ = state.querySellBase(input)
		} else {
			output = state.querySellQuote(input)
		}
		return output, gas, nil
	}
}

func (p *dodoV1Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	var bias *big.Int
	if from.Equals(p.base) {
		data, _ = p.Abi.Pack("sellBaseToken", amount, constants.BigZero, []byte{})
		bias = big.NewInt(4)
	} else {
		data, _ = p.Abi.Pack("buyBaseToken", args.Output, amount, []byte{})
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

func (p *dodoV1Protocol) normalizeOraclePrice(price *big.Int) *big.Int {
	// patch for some pools
	if p.ChainId() == chain.Eth {
		if p.Address() == common.HexToAddress("0x1A7fE5D6f0BB2D071E16BDD52C863233BBFd38e9") {
			return price.Div(constants.BigPows[24], price)
		}
	}
	return price.Mul(price, constants.BigPows[18-p.base.Decimals()]).Div(price, big.NewInt(100))
}

func (p *dodoV1Protocol) processBlockLogs(state *v1State, logs []*types.Log, header *types.Header) (*v1State, error) {
	// find all indices of SellBaseToken event and BuyBaseToken event
	indices := make([]int, 0)
	for i, log := range logs {
		if log.Topics[0] == p.Abi.Events["SellBaseToken"].ID || log.Topics[0] == p.Abi.Events["BuyBaseToken"].ID {
			indices = append(indices, i)
		}
	}
	// var move int
	// if state.MtFeeRate.Cmp(constants.BigZero) > 0 {
	// 	move = 5
	// } else {
	// 	move = 3
	// }
	idx := 0
	// process SellBaseToken event and BuyBaseToken event before any related transfers
	for _, i := range indices {
		move := i - idx
		replace := append([]*types.Log{logs[i]}, logs[i-move:i]...)
		logs = goslices.Replace(logs, i-move, i+1, replace...)
		idx = i + 1
	}
	return p.ProcessLogs(state, logs, header)
}

func (p *dodoV1Protocol) processLog(s *v1State, log *types.Log, header *types.Header) (*v1State, error) {
	if log.Address == p.oracle {
		if log.Topics[0] == constants.ChainlinkAnswerUpdatedEventId {
			c := s.clone()
			price := log.Topics[1].Big()
			c.OraclePrice = p.normalizeOraclePrice(price)
			return c, nil
		}
	} else if log.Address != p.Address() {
		// token transfer logs
		if ok, from, to := state.UnpackTokenTransfer(log); !ok || (from != p.Address() && to != p.Address()) {
			return nil, nil
		}
		transfer := new(erc20.ERC20Transfer)
		if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		if transfer.From == p.Address() {
			// transfer out
			if log.Address == p.base.Address() {
				c.B = new(big.Int).Sub(c.B, transfer.Value)
			} else {
				c.Q = new(big.Int).Sub(c.Q, transfer.Value)
			}
			transfer.Raw = *log
			p.lastTransfer = transfer
		} else if transfer.To == p.Address() {
			// transfer in
			if log.Address == p.base.Address() {
				c.B = new(big.Int).Add(c.B, transfer.Value)
			} else {
				c.Q = new(big.Int).Add(c.Q, transfer.Value)
			}
		}
		return c, nil
	}

	switch log.Topics[0] {
	case p.Abi.Events["UpdateK"].ID:
		event := new(dodo.DodoV1PoolUpdateK)
		if err := state.Unpack(event, "UpdateK", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.K = event.NewK
		return c, nil
	case p.Abi.Events["UpdateLiquidityProviderFeeRate"].ID:
		event := new(dodo.DodoV1PoolUpdateLiquidityProviderFeeRate)
		if err := state.Unpack(event, "UpdateLiquidityProviderFeeRate", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.LpFeeRate = event.NewLiquidityProviderFeeRate
		return c, nil
	case p.Abi.Events["UpdateMaintainerFeeRate"].ID:
		event := new(dodo.DodoV1PoolUpdateMaintainerFeeRate)
		if err := state.Unpack(event, "UpdateMaintainerFeeRate", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.MtFeeRate = event.NewMaintainerFeeRate
		return c, nil
	case p.Abi.Events["Deposit"].ID:
		event := new(dodo.DodoV1PoolDeposit)
		if err := state.Unpack(event, "Deposit", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		if event.IsBaseToken {
			c.B0 = new(big.Int).Add(c.B0, event.Amount)
		} else {
			c.Q0 = new(big.Int).Add(c.Q0, event.Amount)
		}
		return c, nil
	case p.Abi.Events["Donate"].ID:
		event := new(dodo.DodoV1PoolDonate)
		if err := state.Unpack(event, "Donate", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		if event.IsBaseToken {
			c.B0 = new(big.Int).Add(c.B0, event.Amount)
		} else {
			c.Q0 = new(big.Int).Add(c.Q0, event.Amount)
		}
		return c, nil
	case p.Abi.Events["Withdraw"].ID:
		event := new(dodo.DodoV1PoolWithdraw)
		if err := state.Unpack(event, "Withdraw", p.Abi, log); err != nil {
			return nil, err
		}
		transfer := p.lastTransfer
		if transfer == nil {
			// missing preceding transfer log
			return nil, state.ErrInvalidLogReceived
		}
		p.lastTransfer = nil
		c := s.clone()
		// the amount in Withdraw event may be incorrect
		if event.IsBaseToken {
			if transfer.Raw.Address != p.base.Address() {
				// mismatched transfer log
				return nil, state.ErrInvalidLogReceived
			}
			c.B0 = new(big.Int).Sub(c.B0, transfer.Value)
		} else {
			if transfer.Raw.Address != p.quote.Address() {
				// mismatched transfer log
				return nil, state.ErrInvalidLogReceived
			}
			c.Q0 = new(big.Int).Sub(c.Q0, transfer.Value)
		}
		return c, nil
	case p.Abi.Events["ChargePenalty"].ID:
		event := new(dodo.DodoV1PoolChargePenalty)
		if err := state.Unpack(event, "ChargePenalty", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		if event.IsBaseToken {
			c.B0 = new(big.Int).Sub(c.B0, event.Amount)
		} else {
			c.Q0 = new(big.Int).Sub(c.Q0, event.Amount)
		}
		return c, nil
	case p.Abi.Events["SellBaseToken"].ID:
		event := new(dodo.DodoV1PoolSellBaseToken)
		if err := state.Unpack(event, "SellBaseToken", p.Abi, log); err != nil {
			return nil, err
		}
		// reuse the calculation logic
		_, u := s.querySellBase(event.PayBase)
		c := s.clone()
		c.B0 = u.B0
		c.Q0 = u.Q0
		c.RStatus = u.RStatus
		return c, nil
	case p.Abi.Events["BuyBaseToken"].ID:
		event := new(dodo.DodoV1PoolBuyBaseToken)
		if err := state.Unpack(event, "BuyBaseToken", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		return c.queryBuyBase(event.ReceiveBase), nil
	default:
		return nil, nil
	}
}
