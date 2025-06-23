package hashflow

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/abis/generated/hashflow"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
)

type hashflowV3Protocol struct {
	rfq.BaseStatefulRfqProtocol[hashflowV3State]

	marketMaker string
	tokens      set.Set[common.Address]
	pauser      *rfq.RfqPauser
}

func (p *hashflowV3Protocol) Supports(t token.Token) bool {
	return p.tokens.Has(hashflowToken(t))
}

func (p *hashflowV3Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || state.Pauser.Paused() || time.Since(state.Timestamp) > rfq.StateDuration {
		return nil
	}
	pair := fmt.Sprintf("%s%s%s", hashflowToken(from), constants.PairSep, hashflowToken(to))
	if len(state.Levels[pair]) == 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 100_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *hashflowV3Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()

	req := new(signReqeustV3)
	req.Source = "openocean"
	req.BaseChain.ChainType = "evm"
	req.BaseChain.ChainId = p.ChainId()
	req.QuoteChan.ChainType = "evm"
	req.QuoteChan.ChainId = p.ChainId()
	req.Rfqs[0].Base = hashflowToken(from)
	req.Rfqs[0].Quote = hashflowToken(to)
	req.Rfqs[0].BaseAmount = amount.String()
	req.Rfqs[0].Trader = b.Request.Caller
	req.Rfqs[0].EffectiveTrader = b.DstReceiver()
	req.Rfqs[0].MarketMakers = []string{p.marketMaker}

	sign, err := p.Factory().(*HashflowV3ProtocolFactory).client.sign(req)
	if err != nil || sign.Err.Code != 0 {
		if err == nil {
			err = fmt.Errorf("hashflowV3 maker %s error: %s", p.marketMaker, sign.Err.Msg)
			p.pauser.PauseDuration(30 * time.Minute) // TODO pause by market maker and pair
		}
		panic(err)
	}
	q := &sign.Quotes[0].Quote
	baseAmount, _ := new(big.Int).SetString(q.BaseAmount, 0)
	quoteAmount, _ := new(big.Int).SetString(q.QuoteAmount, 0)
	var txId [32]byte
	hex.Decode(txId[:], []byte(q.TxId[2:]))
	var signature []byte
	if p.Factory().ChainId() == chain.Eth && !strings.HasPrefix(sign.Quotes[0].Signature, "0x") {
		signature, _ = hex.DecodeString(sign.Quotes[0].Signature)
	} else {
		signature, _ = hex.DecodeString(sign.Quotes[0].Signature[2:])
	}

	data, _ := p.Abi.Pack("tradeRFQT", hashflow.IQuoteRFQTQuote{
		Pool:                     q.Pool,
		ExternalAccount:          q.ExternalAccount,
		Trader:                   q.Trader,
		EffectiveTrader:          q.EffectiveTrader,
		BaseToken:                q.Base,
		QuoteToken:               q.Quote,
		EffectiveBaseTokenAmount: baseAmount,
		BaseTokenAmount:          baseAmount,
		QuoteTokenAmount:         quoteAmount,
		QuoteExpiry:              q.Expiry,
		Nonce:                    q.Nonce,
		Txid:                     txId,
		Signature:                signature,
	})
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
	b.SetRfqDeadline(q.Expiry.Uint64())
}

func (p *hashflowV3Protocol) setPriceLevel(levels []priceLevelV3) {
	state := make(map[string][]price)
	for i := range levels {
		p.tokens.Add(levels[i].Pair.Base)
		p.tokens.Add(levels[i].Pair.Quote)

		pair := fmt.Sprintf("%s%s%s", levels[i].Pair.Base, constants.PairSep, levels[i].Pair.Quote)
		prices := make([]price, len(levels[i].Levels))
		for j := range levels[i].Levels {
			prices[j].Q, _ = new(big.Float).SetString(levels[i].Levels[j].Q)
			prices[j].P, _ = new(big.Float).SetString(levels[i].Levels[j].P)
		}
		state[pair] = prices
	}
	p.StatefulLogSubscriber.SetState(&hashflowV3State{Levels: state, Pauser: p.pauser, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}

func (p *hashflowV3Protocol) destroy() {
	p.pauser.PauseDuration(time.Until(constants.DeadlineTime))
	p.StatefulLogSubscriber.SetState(&hashflowV3State{Pauser: p.pauser}, p.Factory().Context().LatestBlockNumber())
	p.Factory().Context().DeleteProtocol(p.Id())
}

func (p *hashflowV3Protocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if config.Slave() && state != nil {
		s := state.(*hashflowV3State)
		p.pauser.Update(s.Pauser)
		for pair := range s.Levels {
			parts := strings.Split(pair, constants.PairSep)
			p.tokens.Add(common.HexToAddress(parts[0]))
			p.tokens.Add(common.HexToAddress(parts[1]))
		}
	}
	return state, blockNumber, err
}
