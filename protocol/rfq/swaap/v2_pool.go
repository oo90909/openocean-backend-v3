package swaap

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type swaapRfqProtocol struct {
	rfq.BaseStatefulRfqProtocol[swaapRfqState]

	tokens set.Set[common.Address]
	pairs  set.Set[string]
}

func (p *swaapRfqProtocol) Supports(t token.Token) bool {
	return p.tokens.Has(swaapRfqToken(t))
}

func (p *swaapRfqProtocol) InvolvesPair(from, to token.Token) bool {
	pair1 := fmt.Sprintf("%s%s%s", swaapRfqToken(from), constants.PairSep, swaapRfqToken(to))
	pair2 := fmt.Sprintf("%s%s%s", swaapRfqToken(to), constants.PairSep, swaapRfqToken(from))
	return p.pairs.Has(pair1) || p.pairs.Has(pair2)
}

func (p *swaapRfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || time.Since(state.Timestamp) > rfq.StateDuration || !p.InvolvesPair(from, to) {
		return nil
	}
	gas := big.NewInt(220_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *swaapRfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()

	req := new(signRequest)
	req.Origin = b.Request.Caller.String()
	req.Sender = b.Request.Caller.String()
	req.Recipient = b.Request.Caller.String()
	req.Timestamp = time.Now().Unix()
	req.OrderType = 1
	req.TokenIn = swaapRfqToken(from).String()
	req.TokenOut = swaapRfqToken(to).String()
	req.Amount = amount.String()
	req.Tolerance = 0.03
	req.NetworkID = uint64(p.ChainId())
	req.ReferralFees = 0.0001
	sign, err := p.Factory().(*SwaapRfqProtocolFactory).client.sign(req)
	if err != nil || !sign.Success {
		panic(err)
	}

	value := constants.BigZero
	if from.Native() {
		value = amount
	}
	data, _ := hex.DecodeString(sign.Calldata[2:])
	call := b.BuildCallWithTargetAndValue(data, p.Address(), value)

	if from.Native() {
		b.Append(call)
	} else {
		approve, _ := b.SafeApproveCall(from, p.Address(), amount)
		b.Append(approve, call)
	}
	b.SetRfqDeadline(sign.Expiration)
}

func (p *swaapRfqProtocol) setOrderBooks(orderbooks *orderBooks) {
	state := make(map[string][]stateLevel)
	tokenList := set.NewSyncMapSet[common.Address]()
	pairs := set.NewSyncMapSet[string]()
	for k, v := range orderbooks.Levels {
		tokens := strings.Split(k, "/")
		baseToken := common.HexToAddress(tokens[0])
		quoteToken := common.HexToAddress(tokens[1])
		tokenList.Add(baseToken)
		tokenList.Add(quoteToken)

		pair1 := fmt.Sprintf("%s%s%s", baseToken, constants.PairSep, quoteToken)
		stateLevels1 := make([]stateLevel, len(v.Bids))
		for bi, bv := range v.Bids {
			stateLevels1[bi].Level = big.NewFloat(bv.Level)
			stateLevels1[bi].Price = big.NewFloat(bv.Price)
		}
		if len(stateLevels1) > 0 {
			pairs.Add(pair1)
			state[pair1] = stateLevels1
		}

		pair2 := fmt.Sprintf("%s%s%s", quoteToken, constants.PairSep, baseToken)
		stateLevels2 := make([]stateLevel, len(v.Asks))
		for ai, av := range v.Asks {
			av = inversePrice(av)
			stateLevels2[ai].Level = big.NewFloat(av.Level)
			stateLevels2[ai].Price = big.NewFloat(av.Price)
		}
		if len(stateLevels2) > 0 {
			pairs.Add(pair2)
			state[pair2] = stateLevels2
		}
	}
	p.tokens = tokenList
	p.pairs = pairs
	p.StatefulLogSubscriber.SetState(&swaapRfqState{Levels: state, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}
