package dexalot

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

type dexalotRfqProtocol struct {
	rfq.BaseStatefulRfqProtocol[dexalotRfqState]

	pairs  map[string][2]string
	tokens set.Set[common.Address]
	user   common.Address // Hot Wallet
}

func (p *dexalotRfqProtocol) Supports(t token.Token) bool {
	return p.tokens.Has(common.HexToAddress(dexalotRfqToken(t)))
}

func (p *dexalotRfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || time.Since(state.Timestamp) > rfq.StateDuration {
		return nil
	}
	pair := strings.Join([]string{dexalotRfqToken(from), dexalotRfqToken(to)}, constants.PairSep)
	if o, ok := state.Orderbooks[pair]; !ok || len(o.Orderbook) == 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *dexalotRfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()

	sign, err := p.Factory().(*DexalotRfqProtocolFactory).client.sign(&signReq{
		ChainID:     p.ChainId().String(),
		UserAddress: p.user,
		TakerAsset:  common.HexToAddress(dexalotRfqToken(from)),
		MakerAsset:  common.HexToAddress(dexalotRfqToken(to)),
		TakerAmount: amount.String(),
		Executor:    b.Request.Caller,
	})
	if err != nil || sign.Tx.Data == "" {
		panic(err)
	}

	data, _ := hex.DecodeString(sign.Tx.Data[2:])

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
	b.SetRfqDeadline(uint64(sign.Order.Expiry))
}

func (p *dexalotRfqProtocol) setPairs(newPairs pairs) {
	pairs := make(map[string][2]string)
	for k, v := range newPairs {
		pairs[k] = [2]string{v.BaseAddress, v.QuoteAddress}
	}
	p.pairs = pairs
}

func (p *dexalotRfqProtocol) setPrices(orderbooks prices) {
	state := make(map[string]orderbook)

	tokens := set.NewSyncMapSet[common.Address]()
	p.tokens.Range(func(t common.Address) bool {
		return tokens.Add(t)
	})

	for k, v := range orderbooks {
		value, exists := p.pairs[k]
		if !exists {
			continue
		}
		base := common.HexToAddress(value[0])
		quote := common.HexToAddress(value[1])
		if !tokens.Remove(base) {
			p.tokens.Add(base)
		}
		if !tokens.Remove(quote) {
			p.tokens.Add(quote)
		}

		pair := fmt.Sprintf("%s%s%s", base, constants.PairSep, quote)
		state[pair] = orderbook{Orderbook: v.Bids, Side: true}

		pair = fmt.Sprintf("%s%s%s", quote, constants.PairSep, base)
		state[pair] = orderbook{Orderbook: v.Asks, Side: false}
	}
	tokens.Range(func(t common.Address) bool {
		return p.tokens.Remove(t)
	})

	p.StatefulLogSubscriber.SetState(&dexalotRfqState{Orderbooks: state, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}

func (p *dexalotRfqProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if config.Slave() && state != nil {
		s := state.(*dexalotRfqState)
		for pair := range s.Orderbooks {
			parts := strings.Split(pair, constants.PairSep)
			p.tokens.Add(common.HexToAddress(parts[0]))
			p.tokens.Add(common.HexToAddress(parts[1]))
		}
	}
	return state, blockNumber, err
}
