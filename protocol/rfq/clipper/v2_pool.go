package clipper

import (
	"encoding/hex"
	"math/big"
	"time"

	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
)

type clipperRfqV2Protocol struct {
	*clipperRfqProtocol
}

func (p *clipperRfqV2Protocol) refreshOffchainState() {
	for {
		offchain, err := p.Factory().(*ClipperRfqV2ProtocolFactory).client.offchainStateV2(p.ChainId())
		if err != nil {
			p.Logger.Warn().Str("refresh", "OffchainStateV2").Stringer("timeout", p.Factory().(*ClipperRfqV2ProtocolFactory).client.c.Timeout).Err(err).Send()
		} else {
			for _, poolInfo := range offchain.Pools {
				if poolInfo.Pool.Address == p.Address() {
					poolInfo.Timestamp = offchain.Timestamp
					p.offchain.Set(&poolInfo)

					state := p.StaleState()
					if state != nil {
						p.UpdateStateInRedis(state)
					}
				}
			}
		}
		<-time.NewTimer(5 * time.Second).C // refresh every 5 seconds
	}
}

func (p *clipperRfqV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	offchain := p.offchain.Get()
	input := offchain.assetsOf(from)
	output := offchain.assetsOf(to)

	_, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}
	receiver := p.Receiver(b, args)

	amount := b.EffectiveInput()
	msg := []byte("OpenOcean")
	aux := make([]byte, hex.EncodedLen(len(msg)))
	hex.Encode(aux, msg)

	sign, err := p.Factory().(*ClipperRfqV2ProtocolFactory).client.signV2(p.ChainId(), &quoteV2Request{
		ChainId:           uint(p.ChainId()),
		InputAssetSymbol:  input.Name,
		OutputAssetSymbol: output.Name,
		PoolAddress:       p.Address(),
		InputAmount:       amount.String(),
		Destination:       receiver,
		Sender:            b.DstReceiver(),
		AuxData:           string(aux),
		//CallData:          true,
		TimeInSeconds: offchain.Pool.DefaultTimeInSeconds,
	})
	if err != nil {
		panic(err)
	}
	inputAmount, _ := new(big.Int).SetString(sign.InputAmount, 0)
	goodUntil, _ := new(big.Int).SetString(sign.GoodUntil, 0)

	calldata := make([]byte, hex.DecodedLen(len(sign.CallData)))
	hex.Decode(calldata[:], []byte(sign.CallData[2:]))
	data := calldata
	call := b.BuildCallWithTarget(data, p.Address())

	if directRoute || (len(args.Siblings) == 0 && args.PrevSendable()) {
		// already transferred into this pool
		b.Append(call)
	} else {
		transfer, _ := b.SafeTransferCall(from, p.Address(), inputAmount)
		b.Append(transfer, call)
	}
	deadline := uint32(goodUntil.Uint64())
	b.SetRfqDeadline(uint64(deadline))
}
