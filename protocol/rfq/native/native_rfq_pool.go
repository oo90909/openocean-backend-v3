package native

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"backend.v3/abis/generated/native"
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

type nativeRfqProtocol struct {
	rfq.BaseStatefulRfqProtocol[nativeRfqState]

	chainName string
	tokens    set.Set[common.Address]
	pauser    *rfq.RfqPauser
}

func (p *nativeRfqProtocol) Supports(t token.Token) bool {
	return p.tokens.Has(common.HexToAddress(nativeRfqToken(t)))
}

func (p *nativeRfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || state.Pauser.Paused() || time.Since(state.Timestamp) > rfq.StateDuration {
		return nil
	}
	pair := strings.Join([]string{nativeRfqToken(from), nativeRfqToken(to)}, constants.PairSep)
	if _, ok := state.Levels[pair]; !ok {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 160_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *nativeRfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()
	receiver := p.Receiver(b, args)

	sign, err := p.Factory().(*NativeRfqProtocolFactory).client.sign(signRequest{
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

	var data []byte
	if p.Factory().(*NativeRfqProtocolFactory).version == 2 {
		order := sign.Orders[0]
		var quoteId [16]byte
		hex.Decode(quoteId[:], []byte(order.QuoteID[2:]))
		signature, _ := hex.DecodeString(order.Signature[2:])
		widgetFeeSignature, _ := hex.DecodeString(order.WidgetFeeSignature[2:])
		externalSwapCalldata, _ := hex.DecodeString(order.ExternalSwapCalldata[2:])
		data, _ = p.Abi.Pack(sign.FunctionCall, native.IQuoteRFQTQuote{
			Pool:              order.Pool,
			Signer:            order.Signer,
			Recipient:         order.Recipient,
			SellerToken:       order.SellerToken,
			BuyerToken:        order.BuyerToken,
			SellerTokenAmount: toBig(order.SellerTokenAmount),
			BuyerTokenAmount:  toBig(order.BuyerTokenAmount),
			DeadlineTimestamp: order.DeadlineTimestamp,
			Nonce:             order.Nonce,
			QuoteId:           quoteId,
			MultiHop:          order.MultiHop,
			Signature:         signature,
			WidgetFee: native.IQuoteWidgetFee{
				FeeRecipient: order.WidgetFee.FeeRecipient,
				FeeRate:      toBig(order.WidgetFee.FeeRate),
			},
			WidgetFeeSignature:   widgetFeeSignature,
			ExternalSwapCalldata: externalSwapCalldata,
			AmountOutMinimum:     constants.BigZero,
		})
	} else if sign.FunctionCall == "tradeRFQT" {
		order := sign.Orders[0]
		var quoteId [16]byte
		hex.Decode(quoteId[:], []byte(order.QuoteID[2:]))
		signature, _ := hex.DecodeString(order.Signature[2:])
		widgetFeeSignature, _ := hex.DecodeString(order.WidgetFeeSignature[2:])
		externalSwapCalldata, _ := hex.DecodeString(order.ExternalSwapCalldata[2:])
		data, _ = p.Abi.Pack(sign.FunctionCall, native.INativeRfqPoolRFQTQuote{
			Pool:                       order.Pool,
			Signer:                     order.Signer,
			Recipient:                  order.Recipient,
			SellerToken:                order.SellerToken,
			BuyerToken:                 order.BuyerToken,
			EffectiveSellerTokenAmount: toBig(order.EffectiveSellerTokenAmount),
			SellerTokenAmount:          toBig(order.SellerTokenAmount),
			BuyerTokenAmount:           toBig(order.BuyerTokenAmount),
			DeadlineTimestamp:          order.DeadlineTimestamp,
			Nonce:                      order.Nonce,
			QuoteId:                    quoteId,
			MultiHop:                   order.MultiHop,
			Signature:                  signature,
			WidgetFee: native.INativeRouterWidgetFee{
				Signer:       order.WidgetFee.Signer,
				FeeRecipient: order.WidgetFee.FeeRecipient,
				FeeRate:      toBig(order.WidgetFee.FeeRate),
			},
			WidgetFeeSignature:   widgetFeeSignature,
			ExternalSwapCalldata: externalSwapCalldata,
			AmountOutMinimum:     constants.BigZero,
		})
	} else {
		amountIn, _ := new(big.Int).SetString(sign.AmountIn, 0)
		calldata, _ := hex.DecodeString(sign.Calldata[2:])
		widgetFeeSignature, _ := hex.DecodeString(sign.WidgetFeeSignature[2:])
		data, _ = p.Abi.Pack(sign.FunctionCall, native.INativeRouterExactInputParams{
			Orders:           calldata,
			Recipient:        receiver,
			AmountIn:         amountIn,
			AmountOutMinimum: constants.BigZero,
			WidgetFee: native.INativeRouterWidgetFee{
				Signer:       sign.WidgetFee.Signer,
				FeeRecipient: sign.WidgetFee.FeeRecipient,
				FeeRate:      sign.WidgetFee.FeeRate,
			},
			WidgetFeeSignature:    widgetFeeSignature,
			FallbackSwapDataArray: sign.FallbackSwapDataArray,
		})
	}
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

func (p *nativeRfqProtocol) setOrderBooks(orders []orderBook) {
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
			minimum := new(big.Float).SetFloat64(orders[i].MinimumInBase)

			state[pair] = &levels{
				Prices:  prices,
				Minimum: minimum,
			}
		}
	}
	tokens.Range(func(t common.Address) bool {
		return p.tokens.Remove(t)
	})

	p.StatefulLogSubscriber.SetState(&nativeRfqState{Levels: state, Pauser: p.pauser, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}

func (p *nativeRfqProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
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

func toBig(str string) *big.Int {
	res, _ := new(big.Int).SetString(str, 0)
	return res
}
