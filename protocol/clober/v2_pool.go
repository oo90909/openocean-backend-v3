package clober

import (
	"encoding/json"
	"math/big"
	"sort"
	"time"

	"backend.v3/abis/generated/clober"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type Liquidity struct {
	Tick  *big.Int `json:"tick"`
	Depth uint64   `json:"depth"`
}

type cloberV2Protocol struct {
	protocol.BaseStatefulProtocol[cloberV2State]

	bookId   *big.Int
	unitSize *big.Int
	base     token.Token
	quote    token.Token
}

func (p *cloberV2Protocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *cloberV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	if raw == nil {
		return &cloberV2State{IsOpened: false}
	}
	raws := raw.([]any)
	isOpened := raws[0].(bool)
	var result []Liquidity
	jsonBytes, _ := json.Marshal(raws[1])
	json.Unmarshal(jsonBytes, &result)
	depths := make([]levelsDepths, 0, len(result))
	for _, v := range result {
		depths = append(depths, levelsDepths{
			Tick:       v.Tick,
			UnitAmount: big.NewInt(int64(v.Depth)),
		})
	}
	sort.Slice(depths, func(i, j int) bool {
		return depths[i].Tick.Cmp(depths[j].Tick) > 0
	})

	return &cloberV2State{
		IsOpened: isOpened,
		UnitSize: p.unitSize,
		Depths:   depths,
	}
}

func (p *cloberV2Protocol) Calls() []*multicall.ContractCall {
	m := multicall.NewContract(p.Factory().(*CloberV2ProtocolFactory).bookManager, v2BookManagerAbi)
	v := multicall.NewContract(p.Factory().(*CloberV2ProtocolFactory).bookViewer, v2BookViewerAbi)
	return []*multicall.ContractCall{
		m.Call("isOpened", p.bookId),
		v.Call("getLiquidity", p.bookId, MAX_TICK, LIQUIDITY_N),
	}
}

func (p *cloberV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || !state.IsOpened {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 180_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from, to, input, p.Factory().(*CloberV2ProtocolFactory).feePolicy), gas, nil
	}
}

func (p *cloberV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	deadline := uint64(time.Now().Add(2 * 60 * time.Second).Unix())
	tokensToSettle := []common.Address{}
	for _, addr := range []token.Token{from, to} {
		if token := cloberV2Token(addr); token != constants.ZeroAddress {
			tokensToSettle = append(tokensToSettle, token)
		}
	}

	bias := big.NewInt(4 + 8*32)
	data, _ := p.Abi.Pack("spend", []clober.IControllerSpendOrderParams{{
		Id:             p.bookId,
		LimitPrice:     constants.BigZero,
		BaseAmount:     amount,
		MinQuoteAmount: constants.BigZero,
		HookData:       []byte{},
	}},
		tokensToSettle,
		[]clober.IControllerERC20PermitParams{},
		deadline,
	)

	value := constants.BigZero
	if from.Native() {
		value = amount
	}
	call := b.BuildCallWithTargetAndValue(data, p.Address(), value)

	if from.Native() {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
	b.SetRfqDeadline(deadline)
}

func (p *cloberV2Protocol) processLog(s *cloberV2State, log *types.Log, header *types.Header) (*cloberV2State, error) {
	switch log.Topics[0] {
	case v2BookManagerAbi.Events["Make"].ID:
		event := new(clober.CloberV2BookManagerMake)
		if err := state.Unpack(event, "Make", v2BookManagerAbi, log); err != nil {
			return nil, err
		}
		if p.bookId.Cmp(event.BookId) == 0 {
			p.Invalidate()
			return nil, nil
		}
		return s, nil
	case v2BookManagerAbi.Events["Open"].ID:
		event := new(clober.CloberV2BookManagerOpen)
		if err := state.Unpack(event, "Open", v2BookManagerAbi, log); err != nil {
			return nil, err
		}
		if p.bookId.Cmp(event.Id) == 0 {
			p.Invalidate()
			return nil, nil
		}
		return s, nil
	case v2BookManagerAbi.Events["Take"].ID:
		event := new(clober.CloberV2BookManagerTake)
		if err := state.Unpack(event, "Take", v2BookManagerAbi, log); err != nil {
			return nil, err
		}
		if p.bookId.Cmp(event.BookId) == 0 {
			p.Invalidate()
			return nil, nil
		}
		return s, nil
	default:
		return nil, nil
	}
}
