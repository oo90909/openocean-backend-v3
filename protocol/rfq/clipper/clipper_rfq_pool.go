package clipper

import (
	"encoding/hex"
	"math/big"
	"slices"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/clipper"
	"backend.v3/abis/generated/erc20"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/rfq"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/core/types"
)

type clipperRfqProtocol struct {
	protocol.BaseStatefulProtocol[clipperRfqState]

	tokens   []token.Token
	client   *clipperClient
	offchain rfq.OffchainState[offchainState] // holding the offchain state
}

func (p *clipperRfqProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	balances := make([]*big.Int, len(raws))
	for i := range raws {
		balances[i] = raws[i].(*big.Int)
	}
	return &clipperRfqState{
		Balances: balances,
		Offchain: &p.offchain, // refer to the pointer in the protocol
	}
}

func (p *clipperRfqProtocol) Calls() []*multicall.ContractCall {
	calls := make([]*multicall.ContractCall, len(p.tokens))
	for i, token := range p.tokens {
		calls[i] = multicall.NewContract(token.Address(), abis.Erc20Abi).Call("balanceOf", p.Address())
	}
	return calls
}

func (p *clipperRfqProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *clipperRfqProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	if !args.PrevSupportExactOutput() {
		return nil
	}
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	if offchain := p.offchain.Get(); offchain == nil || time.Since(offchain.Timestamp) > rfq.StateDuration {
		return nil
	}
	fromIndex := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(from) })
	toIndex := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(to) })
	if fromIndex < 0 || toIndex < 0 {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 120_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, fromIndex, toIndex, input), gas, nil
	}
}

func (p *clipperRfqProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	offchain := p.offchain.Get()
	input := offchain.assetsOf(from)
	output := offchain.assetsOf(to)

	_, directRoute := b.SingleAndDirectRoute()
	if directRoute {
		b.SrcReceiver = p.Address()
	}
	receiver := p.Receiver(b, args)

	amount := b.EffectiveInput()
	quote, err := p.client.quote(&quoteRequest{
		ChainId:           uint(p.ChainId()),
		InputAssetSymbol:  input.Name,
		OutputAssetSymbol: output.Name,
		InputAmount:       amount.String(),
		TimeInSeconds:     offchain.Pool.DefaultTimeInSeconds,
	})
	if err != nil {
		panic(err)
	}
	sign, err := p.client.sign(&signRequest{
		QuoteId:     quote.Id,
		Destination: receiver,
		Sender:      b.DstReceiver(),
	})
	if err != nil {
		panic(err)
	}

	inputAmount, _ := new(big.Int).SetString(sign.InputAmount, 0)
	outputAmount, _ := new(big.Int).SetString(sign.OutputAmount, 0)
	goodUntil, _ := new(big.Int).SetString(sign.GoodUntil, 0)
	var r, s [32]byte
	hex.Decode(r[:], []byte(sign.Signature.R[2:]))
	hex.Decode(s[:], []byte(sign.Signature.S[2:]))
	msg := []byte("OpenOcean")
	aux := make([]byte, hex.EncodedLen(len(msg)))
	hex.Encode(aux, msg)
	data, _ := p.Abi.Pack(
		"swap",
		sign.InputAsset,
		sign.OutputAsset,
		inputAmount,
		outputAmount,
		goodUntil,
		sign.Destination,
		clipper.ClipperCommonExchangeSignature{V: sign.Signature.V, R: r, S: s},
		aux,
	)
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

func (p *clipperRfqProtocol) processLog(s *clipperRfqState, log *types.Log, header *types.Header) (*clipperRfqState, error) {
	if log.Address != p.Address() {
		// token transfer logs
		if ok, from, to := state.UnpackTokenTransfer(log); !ok || (from != p.Address() && to != p.Address()) {
			return nil, nil
		}
		transfer := new(erc20.ERC20Transfer)
		if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
			return nil, err
		}

		idx := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == log.Address })
		amount := new(big.Int).Set(transfer.Value)
		if transfer.From == p.Address() {
			amount = amount.Neg(amount)
		}
		balances := make([]*big.Int, len(s.Balances))
		for i, balance := range s.Balances {
			if i == idx {
				balances[i] = new(big.Int).Add(balance, amount)
			} else {
				balances[i] = balance
			}
		}
		return &clipperRfqState{Balances: balances, Offchain: s.Offchain}, nil
	}

	return nil, nil
}

func (p *clipperRfqProtocol) refreshOffchainState() {
	for {
		offchain, err := p.client.offchainState(p.ChainId())
		if err != nil {
			p.Logger.Warn().Str("refresh", "OffchainState").Stringer("timeout", p.client.c.Timeout).Err(err).Send()
		} else {
			p.offchain.Set(offchain)
			// update state into redis
			state := p.StaleState()
			if state != nil {
				p.UpdateStateInRedis(state)
			}
		}

		<-time.NewTimer(5 * time.Second).C // refresh every 5 seconds
	}
}

func (p *clipperRfqProtocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		cast := state.(*clipperRfqState)
		p.offchain.Set(cast.Offchain.Get())
		cast.Offchain = &p.offchain
	}
	return state, blockNumber, err
}
