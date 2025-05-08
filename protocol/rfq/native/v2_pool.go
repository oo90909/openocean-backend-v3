package native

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

type nativeV2RfqProtocol struct {
	rfq.BaseStatefulRfqProtocol[nativeV2RfqState]

	tokens set.Set[common.Address]
}

func (p *nativeV2RfqProtocol) Supports(t token.Token) bool {
	return p.tokens.Has(nativeRfqToken(t))
}

func (p *nativeV2RfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || time.Since(state.Timestamp) > rfq.StateDuration {
		return nil
	}
	pair := fmt.Sprintf("%s%s%s", nativeRfqToken(from), constants.PairSep, nativeRfqToken(to))
	if _, ok := state.Levels[pair]; !ok {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 400_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *nativeV2RfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()
	receiver := p.Receiver(b, args)

	sign, err := p.Factory().(*NativeV2RfqProtocolFactory).client.sign(signRequestV2{
		TokenIn:  nativeRfqToken(from),
		TokenOut: nativeRfqToken(to),
		Amount:   amount,
		Sender:   b.Request.Caller,
		Receiver: receiver,
	})
	if err != nil || !sign.Success {
		panic(err)
	}

	value := constants.BigZero
	if from.Native() {
		value = amount
	}
	data, _ := hex.DecodeString(sign.TxRequest.Calldata[2:])
	call := b.BuildCallWithTargetAndValue(data, p.Address(), value)

	if from.Native() {
		b.Append(call)
	} else {
		approve, _ := b.SafeApproveCall(from, p.Address(), amount)
		b.Append(approve, call)
	}
	b.SetRfqDeadline(sign.Orders[0].DeadlineTimestamp.Uint64())
}

func (p *nativeV2RfqProtocol) setOrderBooks(orders []orderBookV2) {
	state := make(map[string]*levelsV2)

	tokens := set.NewMapSet[common.Address]()
	p.tokens.Range(func(t common.Address) bool {
		return tokens.Add(t)
	})

	for i := range orders {
		if orders[i].Side == "bid" && len(orders[i].Levels) > 0 {
			// TODO seems no asks for now
			base := orders[i].Base
			quote := orders[i].Quote
			if !tokens.Remove(base) {
				p.tokens.Add(base)
			}
			if !tokens.Remove(quote) {
				p.tokens.Add(quote)
			}
			pair := fmt.Sprintf("%s%s%s", base, constants.PairSep, quote)

			prices := make([][2]*big.Float, len(orders[i].Levels))
			for j := range orders[i].Levels {
				prices[j] = [2]*big.Float{
					new(big.Float).SetFloat64(orders[i].Levels[j][0]),
					new(big.Float).SetFloat64(orders[i].Levels[j][1]),
				}
			}

			state[pair] = &levelsV2{
				Prices: prices,
			}
		}
	}
	tokens.Range(func(t common.Address) bool {
		return p.tokens.Remove(t)
	})

	p.StatefulLogSubscriber.SetState(&nativeV2RfqState{Levels: state, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}

func (p *nativeV2RfqProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if config.Slave() && state != nil {
		s := state.(*nativeV2RfqState)
		for pair := range s.Levels {
			parts := strings.Split(pair, constants.PairSep)
			p.tokens.Add(common.HexToAddress(parts[0]))
			p.tokens.Add(common.HexToAddress(parts[1]))
		}
	}
	return state, blockNumber, err
}
