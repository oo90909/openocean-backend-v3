package swaap

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
)

type swaapRfqProtocol struct {
	rfq.BaseStatefulRfqProtocol[swaapRfqState]

	tokens set.Set[common.Address]
	pauser *rfq.RfqPauser
}

func (p *swaapRfqProtocol) Supports(t token.Token) bool {
	return p.tokens.Has(common.HexToAddress(swaapRfqToken(t)))
}

func (p *swaapRfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || state.Pauser.Paused() || time.Since(state.Timestamp) > rfq.StateDuration {
		return nil
	}
	pair := strings.Join([]string{swaapRfqToken(from), swaapRfqToken(to)}, constants.PairSep)
	if levels, ok := state.Levels[pair]; !ok || len(levels) == 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 220_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *swaapRfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()
	receiver := p.Receiver(b, args)

	quote, err := p.Factory().(*SwaapRfqProtocolFactory).client.quote(&quoteRequest{
		Origin:       b.DstReceiver(),
		Sender:       b.Request.Caller,
		Recipient:    receiver,
		Timestamp:    time.Now().Unix(),
		OrderType:    1, // order type enum: 1 for SELL, 2 for BUY
		TokenIn:      common.HexToAddress(swaapRfqToken(from)),
		TokenOut:     common.HexToAddress(swaapRfqToken(to)),
		Amount:       amount.String(),
		Tolerance:    0.1, // price tolerance. should be > 0 or will be mapped to 0.01618034 (1.618034%)
		NetworkID:    p.ChainId(),
		ReferralFees: 0, // e.g. 0.0001 for 1bps
	})
	if err != nil {
		p.pauser.PauseDuration(30 * time.Minute)
		panic(err)
	}

	value := constants.BigZero
	if from.Native() {
		value = amount
	}
	data, _ := hex.DecodeString(quote.Calldata[2:])
	call := b.BuildCallWithTargetAndValue(data, quote.Router, value)

	if from.Native() {
		b.Append(call)
	} else {
		approve, _ := b.SafeApproveCall(from, quote.Router, amount)
		b.Append(approve, call)
	}
	b.SetRfqDeadline(quote.Expiration)
}

func (p *swaapRfqProtocol) setPrices(orderbooks *prices) {
	state := make(map[string][]level)

	tokens := set.NewSyncMapSet[common.Address]()
	p.tokens.Range(func(t common.Address) bool {
		return tokens.Add(t)
	})

	for k, v := range orderbooks.Levels {
		parts := strings.Split(k, "/")
		base := common.HexToAddress(parts[0])
		quote := common.HexToAddress(parts[1])
		if !tokens.Remove(base) {
			p.tokens.Add(base)
		}
		if !tokens.Remove(quote) {
			p.tokens.Add(quote)
		}

		pair := fmt.Sprintf("%s%s%s", base, constants.PairSep, quote)
		levels := make([]level, len(v.Bids))
		for i, bid := range v.Bids {
			levels[i].Q = big.NewFloat(bid.Level)
			levels[i].P = big.NewFloat(bid.Price)
		}
		state[pair] = levels

		pair = fmt.Sprintf("%s%s%s", quote, constants.PairSep, base)
		levels = make([]level, len(v.Asks))
		for i, ask := range v.Asks {
			// inverse level prices for asks
			levels[i].Q = big.NewFloat(ask.Level * ask.Price)
			levels[i].P = big.NewFloat(1 / ask.Price)
		}
		state[pair] = levels
	}
	tokens.Range(func(t common.Address) bool {
		return p.tokens.Remove(t)
	})

	p.StatefulLogSubscriber.SetState(&swaapRfqState{Levels: state, Pauser: p.pauser, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}

func (p *swaapRfqProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if config.Slave() && state != nil {
		s := state.(*swaapRfqState)
		p.pauser.Update(s.Pauser)
		for pair := range s.Levels {
			parts := strings.Split(pair, constants.PairSep)
			p.tokens.Add(common.HexToAddress(parts[0]))
			p.tokens.Add(common.HexToAddress(parts[1]))
		}
	}
	return state, blockNumber, err
}
