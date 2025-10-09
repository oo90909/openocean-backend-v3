package bebop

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

type bebopRfqProtocol struct {
	rfq.BaseStatefulRfqProtocol[bebopRfqState]

	chainName string
	tokens    set.Set[common.Address]
	pauser    *rfq.RfqPauser
}

func (p *bebopRfqProtocol) Supports(t token.Token) bool {
	return p.tokens.Has(common.HexToAddress(bebopRfqToken(t)))
}

func (p *bebopRfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || state.Pauser.Paused() || time.Since(state.Timestamp) > rfq.StateDuration {
		return nil
	}
	pair := strings.Join([]string{bebopRfqToken(from), bebopRfqToken(to)}, constants.PairSep)
	if levels, ok := state.Levels[pair]; !ok || len(levels) == 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 220_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *bebopRfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()
	receiver := p.Receiver(b, args)

	quote, err := p.Factory().(*BebopRfqProtocolFactory).client.quote(p.chainName, &quoteRequest{
		SellTokens:      common.HexToAddress(bebopRfqToken(from)),
		BuyTokens:       common.HexToAddress(bebopRfqToken(to)),
		SellAmounts:     amount.String(),
		TakerAddress:    b.Request.Caller,
		ReceiverAddress: receiver,
		OriginAddress:   b.Request.Account,
	})
	if err != nil || quote.Error.ErrorCode != 0 {
		p.pauser.PauseDuration(5 * time.Minute)
		panic(err)
	}

	value := constants.BigZero
	if from.Native() {
		value = amount
	}
	data, _ := hex.DecodeString(quote.Tx.Data[2:])
	call := b.BuildCallWithTargetAndValue(data, quote.SettlementAddress, value)

	if from.Native() {
		b.Append(call)
	} else {
		approve, _ := b.SafeApproveCall(from, quote.SettlementAddress, amount)
		b.Append(approve, call)
	}
	b.SetRfqDeadline(uint64(quote.Expiry))
}

func (p *bebopRfqProtocol) setPricing(priceUpdate *BebopPricingUpdate) {
	state := make(map[string][]level)

	tokens := set.NewSyncMapSet[common.Address]()
	p.tokens.Range(func(t common.Address) bool {
		return tokens.Add(t)
	})

	for _, v := range priceUpdate.Pairs {
		base := common.BytesToAddress(v.Base)
		quote := common.BytesToAddress(v.Quote)
		if !tokens.Remove(base) {
			p.tokens.Add(base)
		}
		if !tokens.Remove(quote) {
			p.tokens.Add(quote)
		}

		pair := fmt.Sprintf("%s%s%s", base, constants.PairSep, quote)
		levels := make([]level, len(v.Bids)/2)
		for i := 0; i < len(v.Bids); i += 2 {
			levels[i/2].P = big.NewFloat(float64(v.Bids[i]))
			levels[i/2].Q = big.NewFloat(float64(v.Bids[i+1]))
		}
		state[pair] = levels

		pair = fmt.Sprintf("%s%s%s", quote, constants.PairSep, base)
		levels = make([]level, len(v.Asks)/2)
		for i := 0; i < len(v.Asks); i += 2 {
			// inverse quality prices for asks
			levels[i/2].P = big.NewFloat(float64(1 / v.Asks[i]))
			levels[i/2].Q = big.NewFloat(float64(v.Asks[i+1] * v.Asks[i]))
		}
		state[pair] = levels
	}
	tokens.Range(func(t common.Address) bool {
		return p.tokens.Remove(t)
	})

	p.StatefulLogSubscriber.SetState(&bebopRfqState{Levels: state, Pauser: p.pauser, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}

func (p *bebopRfqProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if config.Slave() && state != nil {
		s := state.(*bebopRfqState)
		p.pauser.Update(s.Pauser)
		for pair := range s.Levels {
			parts := strings.Split(pair, constants.PairSep)
			p.tokens.Add(common.HexToAddress(parts[0]))
			p.tokens.Add(common.HexToAddress(parts[1]))
		}
	}
	return state, blockNumber, err
}
