package native

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"backend.v3/abis/generated/native"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
)

type nativeRfqProtocol struct {
	rfq.BaseStatefulRfqProtocol[nativeRfqState]

	tokens set.Set[common.Address]
	pairs  set.Set[string]
}

func (p *nativeRfqProtocol) Supports(t token.Token) bool {
	return p.tokens.Has(nativeRfqToken(t))
}

func (p *nativeRfqProtocol) InvolvesPair(from, to token.Token) bool {
	pair := fmt.Sprintf("%s%s%s", nativeRfqToken(from), constants.PairSep, nativeRfqToken(to))
	return p.pairs.Has(pair)
}

func (p *nativeRfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil || time.Since(state.Timestamp) > rfq.StateDuration {
		return nil
	}
	pair := fmt.Sprintf("%s%s%s", nativeRfqToken(from), constants.PairSep, nativeRfqToken(to))
	if len(state.Levels[pair]) == 0 {
		return nil
	}
	gas := big.NewInt(400_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input), gas, nil
	}
}

func (p *nativeRfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := b.EffectiveInput()

	req := new(signRequest)
	req.Chain = p.Factory().(*NativeRfqProtocolFactory).chainName
	req.TokenIn = nativeRfqToken(from).String()
	req.TokenOut = nativeRfqToken(to).String()
	req.AmountWei = amount.String()
	req.FromAddress = b.Request.Caller.String()
	sign, err := p.Factory().(*NativeRfqProtocolFactory).client.sign(req)
	if err != nil || !sign.Success {
		panic(err)
	}

	functionName := sign.FunctionCall
	amountOutMinimum := constants.BigZero
	var data []byte
	if functionName == "tradeRFQT" {
		order := sign.Orders[0]
		quoteId, _ := hex.DecodeString(order.QuoteID[2:])
		signature, _ := hex.DecodeString(order.Signature[2:])
		widgetFeeSignature, _ := hex.DecodeString(order.WidgetFeeSignature[2:])
		externalSwapCalldata, _ := hex.DecodeString(order.ExternalSwapCalldata[2:])
		data, _ = p.Abi.Pack(functionName, native.INativeRfqPoolRFQTQuote{
			Pool:                       order.Pool,
			Signer:                     order.Signer,
			Recipient:                  order.Recipient,
			SellerToken:                order.SellerToken,
			BuyerToken:                 order.BuyerToken,
			EffectiveSellerTokenAmount: str2BigInt(order.EffectiveSellerTokenAmount),
			SellerTokenAmount:          str2BigInt(order.SellerTokenAmount),
			BuyerTokenAmount:           str2BigInt(order.BuyerTokenAmount),
			DeadlineTimestamp:          order.DeadlineTimestamp,
			Nonce:                      order.Nonce,
			QuoteId:                    [16]byte(quoteId),
			MultiHop:                   order.MultiHop,
			Signature:                  signature,
			WidgetFee: native.INativeRouterWidgetFee{
				Signer:       order.WidgetFee.Signer,
				FeeRecipient: order.WidgetFee.FeeRecipient,
				FeeRate:      str2BigInt(order.WidgetFee.FeeRate),
			},
			WidgetFeeSignature:   widgetFeeSignature,
			ExternalSwapCalldata: externalSwapCalldata,
			AmountOutMinimum:     amountOutMinimum,
		})
	} else {
		amountIn, _ := new(big.Int).SetString(sign.AmountIn, 0)
		calldata, _ := hex.DecodeString(sign.Calldata[2:])
		widgetFeeSignature, _ := hex.DecodeString(sign.WidgetFeeSignature[2:])
		data, _ = p.Abi.Pack(functionName, native.INativeRouterExactInputParams{
			Orders:           calldata,
			Recipient:        b.Request.Caller,
			AmountIn:         amountIn,
			AmountOutMinimum: amountOutMinimum,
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

func (p *nativeRfqProtocol) setOrderBooks(orderbooks []orderBook) {
	state := make(map[string][]stateLevel)
	tokens := set.NewSyncMapSet[common.Address]()
	pairs := set.NewSyncMapSet[string]()
	for i := range orderbooks {
		baseToken := orderbooks[i].BaseAddress
		quoteToken := orderbooks[i].QuoteAddress
		side := orderbooks[i].Side

		pair := fmt.Sprintf("%s%s%s", baseToken, constants.PairSep, quoteToken)
		if side == "ask" {
			pair = fmt.Sprintf("%s%s%s", baseToken, constants.PairSep, quoteToken)
		}
		tokens.Add(baseToken)
		tokens.Add(quoteToken)
		stateLevels := make([]stateLevel, len(orderbooks[i].Levels))
		for j := range orderbooks[i].Levels {
			stateLevels[j][0] = big.NewFloat(orderbooks[i].Levels[j][0])
			stateLevels[j][1] = big.NewFloat(orderbooks[i].Levels[j][1])
		}
		if len(stateLevels) > 0 {
			pairs.Add(pair)
			state[pair] = stateLevels
		}
	}
	p.tokens = tokens
	p.pairs = pairs
	p.StatefulLogSubscriber.SetState(&nativeRfqState{Levels: state, Timestamp: time.Now()}, p.Factory().Context().LatestBlockNumber())
}
