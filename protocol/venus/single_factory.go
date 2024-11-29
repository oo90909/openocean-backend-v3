package venus

import (
	"fmt"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/venus"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type VenusSingleTokenFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	base      token.Token
	oracle    common.Address
	nils      set.Set[common.Address]
	protocols sync.Map
}

func NewVenusSingleTokenConverterFactory(ctx protocol.Context, name name.ProtocolName, base token.Token, converter, oracle common.Address) protocol.Factory {
	f := &VenusSingleTokenFactory{
		base:   base,
		oracle: oracle,
		nils:   set.NewSyncMapSet[common.Address](),
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{converter}, nil)
	f.EnsureBaseFactory(ctx, converter, name)
	f.Abi = abis.Get(venus.VenusSingleTokenConverterABI)
	f.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
	f.BeforeInvalidate = func() bool {
		f.protocols.Range(func(_, value any) bool {
			p := value.(*venusSingleTokenProtocol)
			p.Invalidate()
			return true
		})
		return false
	}
	return f
}

func (f *VenusSingleTokenFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) || !from.Equals(f.base) {
		return nil
	}
	if v, ok := f.protocols.Load(to.Address()); ok {
		return []protocol.Protocol{v.(protocol.Protocol)}
	}
	return nil
}

func (f *VenusSingleTokenFactory) GetProtocolCalls(from token.Token, to token.Token) []*multicall.ContractCall {
	if from.Equals(to) || (!from.Equals(f.base) && !to.Equals(f.base)) {
		return nil
	}
	var quote common.Address
	if from.Equals(f.base) {
		quote = to.Address()
	} else {
		quote = from.Address()
	}
	if _, ok := f.protocols.Load(quote); ok || f.nils.Has(quote) {
		return nil
	}
	c := multicall.NewContract(f.Address, f.Abi)
	return []*multicall.ContractCall{c.Call("conversionConfigurations", f.base.Address(), quote)}
}

func (f *VenusSingleTokenFactory) AfterCalled(from token.Token, to token.Token, calls []*multicall.ContractCall, results []any) []protocol.Protocol {
	if len(results) == 1 && results[0] != nil {
		base, quote := from, to
		if quote.Equals(f.base) {
			base, quote = quote, base
		}
		access := results[0].([]any)[1].(uint8)
		if access == 1 { // ConversionAccessibility.ALL
			p := &venusSingleTokenProtocol{base: base, quote: quote}
			p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.Address}, nil)
			p.EnsureBaseProtocolWithId(f, f.Address, fmt.Sprintf("%s-%s-%s", f.ProtocolName(), f.Address, quote.Address()))
			p.SkipSubscribe()
			p.Abi = f.Abi
			p.Flgs.Sendable = true
			f.protocols.Store(quote.Address(), p)
			return []protocol.Protocol{p}
		} else {
			f.nils.Add(quote.Address())
		}
	}
	return nil
}
