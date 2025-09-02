package native

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type nativeV2RfqProtocol struct {
	nativeRfqProtocol
}

func (p *nativeV2RfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()
	receiver := p.Receiver(b, args)

	sign, err := p.Factory().(*NativeV2RfqProtocolFactory).client.sign(signRequestV2{
		Chain:    p.chainName,
		TokenIn:  common.HexToAddress(nativeRfqToken(from)),
		TokenOut: common.HexToAddress(nativeRfqToken(to)),
		Amount:   amount,
		Sender:   b.Request.Caller,
		Receiver: receiver,
	})
	if err != nil || !sign.Success {
		p.pauser.PauseDuration(5 * time.Minute)
		panic(err)
	}

	// replace calldata actualSellerAmount with amount
	data, _ := hex.DecodeString(sign.TxRequest.Calldata[2:])
	values, _ := p.Abi.Methods["tradeRFQT0"].Inputs.Unpack(data[4:])
	data, _ = p.Abi.Pack("tradeRFQT0", values[0], amount, values[2])

	value := constants.BigZero
	if from.Native() {
		value = amount
	}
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
	state := make(map[string]*levels)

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

			state[pair] = &levels{
				Prices:  prices,
				Minimum: big.NewFloat(0),
			}
		}
	}
	tokens.Range(func(t common.Address) bool {
		return p.tokens.Remove(t)
	})

	p.StatefulLogSubscriber.SetState(&nativeRfqState{Levels: state, Pauser: p.pauser, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}

func (p *nativeV2RfqProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if config.Slave() && state != nil {
		s := state.(*nativeRfqState)
		p.pauser.Update(s.Pauser)
		for pair := range s.Levels {
			parts := strings.Split(pair, constants.PairSep)
			p.tokens.Add(common.HexToAddress(parts[0]))
			p.tokens.Add(common.HexToAddress(parts[1]))
		}
	}
	return state, blockNumber, err
}
