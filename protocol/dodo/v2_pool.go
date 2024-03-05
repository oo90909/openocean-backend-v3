package dodo

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/dodo"
	"backend.v3/abis/generated/erc20"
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

type dodoV2Protocol struct {
	protocol.BaseStatefulProtocol[v2State]

	base  token.Token
	quote token.Token

	// these will only be accessed in processLog(), so no lock is required
	lastBaseTransfer  *erc20.ERC20Transfer
	lastQuoteTransfer *erc20.ERC20Transfer
}

func (p *dodoV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &v2State{Invalid: true}
	}
	raws := raw.([]any)
	first := raws[0].([]any)
	return &v2State{
		I:          first[0].(*big.Int),
		K:          first[1].(*big.Int),
		B:          first[2].(*big.Int),
		Q:          first[3].(*big.Int),
		B0:         first[4].(*big.Int),
		Q0:         first[5].(*big.Int),
		R:          uint8(first[6].(*big.Int).Uint64()),
		LpFeeRate:  raws[1].(*big.Int),
		Maintainer: raws[2].(common.Address),
		MtFeeRate:  raws[3].(*big.Int),
	}
}

func (p *dodoV2Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	fee := multicall.NewContract(p.Factory().(*DodoV2ProtocolFactory).feeRateModel, &feeRateModelAbi)
	return []*multicall.ContractCall{
		mc.Call("getPMMStateForCall"),
		mc.Call("_LP_FEE_RATE_"),
		mc.Call("_MAINTAINER_"),
		fee.Call("getFeeRate", p.Address(), constants.ZeroAddress),
	}
}

// implements state.Consumer
func (p *dodoV2Protocol) NillableState() bool {
	return true
}

func (p *dodoV2Protocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *dodoV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Invalid {
		return nil
	}
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		var output *big.Int
		if from.Equals(p.base) {
			output = state.querySellBase(input)
		} else {
			output = state.querySellQuote(input)
		}
		return output, gas, nil
	}
}

func (p *dodoV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}

	var data []byte
	if from.Equals(p.base) {
		data, _ = p.Abi.Pack("sellBase", receiver)
	} else {
		data, _ = p.Abi.Pack("sellQuote", receiver)
	}
	call := b.BuildCallWithTarget(data, p.Address())

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, bias := b.SafeTransferCall(from, p.Address(), constants.BigOne)
		b.SingleDistributionCall(from, transfer, bias).Append(call)
	}
}

func (p *dodoV2Protocol) processLog(s *v2State, log *types.Log, header *types.Header) (*v2State, error) {
	if log.Address != p.Address() {
		// token transfer logs
		if ok, from, to := state.UnpackTokenTransfer(log); !ok || (from != p.Address() && to != p.Address()) {
			return nil, nil
		}
		transfer := new(erc20.ERC20Transfer)
		if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
			return nil, err
		}
		// transfer out
		transfer.Raw = *log
		if log.Address == p.base.Address() {
			p.lastBaseTransfer = transfer
		} else {
			p.lastQuoteTransfer = transfer
		}
		return nil, nil
	}

	switch log.Topics[0] {
	case p.Abi.Events["LpFeeRateChange"].ID:
		event := new(dodo.DodoV2PoolLpFeeRateChange)
		if err := state.Unpack(event, "LpFeeRateChange", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		c.LpFeeRate = event.NewLpFeeRate
		return c, nil
	case p.Abi.Events["RChange"].ID:
		event := new(dodo.DodoV2PoolRChange)
		if err := state.Unpack(event, "RChange", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone().adjustedTarget()
		c.R = event.NewRState
		return c, nil
	case p.Abi.Events["DODOSwap"].ID:
		event := new(dodo.DodoV2PoolDODOSwap)
		if err := state.Unpack(event, "DODOSwap", p.Abi, log); err != nil {
			return nil, err
		}
		c := s.clone()
		if event.FromToken == p.base.Address() {
			lastTransfer := p.lastQuoteTransfer
			if lastTransfer == nil || lastTransfer.To != c.Maintainer {
				return nil, state.ErrInvalidLogReceived
			}
			c.B = new(big.Int).Add(c.B, event.FromAmount)
			c.Q = new(big.Int).Sub(c.Q, new(big.Int).Add(event.ToAmount, lastTransfer.Value)) // add mtFee
		} else {
			lastTransfer := p.lastBaseTransfer
			if lastTransfer == nil || lastTransfer.To != c.Maintainer {
				return nil, state.ErrInvalidLogReceived
			}
			c.B = new(big.Int).Sub(c.B, new(big.Int).Add(event.ToAmount, lastTransfer.Value)) // add mtFee
			c.Q = new(big.Int).Add(c.Q, event.FromAmount)
		}
		p.lastBaseTransfer = nil
		p.lastQuoteTransfer = nil
		return c.adjustedTarget(), nil
	case p.Abi.Events["BuyShares"].ID, p.Abi.Events["SellShares"].ID:
		return nil, state.ErrInvalidLogReceived
	default:
		return nil, nil
	}

}
