package curve

import (
	"math/big"

	"backend.v3/pkg/multicall"
)

type curveNgProtocol struct {
	*curveV1Protocol
}

func (p *curveNgProtocol) NormalizeState(raw any, blockNumber uint64) any {
	s := p.curveV1Protocol.NormalizeState(raw, blockNumber).(*curveV1State)
	raws := raw.([]any)
	s.Rates = raws[len(raws)-1].([]*big.Int)
	s.Constants.Rates = s.Rates
	return s
}

func (p *curveNgProtocol) Calls() []*multicall.ContractCall {
	calls := p.curveV1Protocol.Calls()
	return append(calls, multicall.NewContract(p.Address(), p.Abi).Call("stored_rates"))
}

type curveMetaNgProtocol struct {
	*curveV1MetaProtocol
}

func (p *curveMetaNgProtocol) NormalizeState(raw any, blockNumber uint64) any {
	s := p.curveV1MetaProtocol.NormalizeState(raw, blockNumber).(*curveV1State)
	raws := raw.([]any)
	s.Rates = raws[len(raws)-1].([]*big.Int)
	s.Constants.Rates = s.Rates
	return s
}

func (p *curveMetaNgProtocol) Calls() []*multicall.ContractCall {
	calls := p.curveV1MetaProtocol.Calls()
	return append(calls, multicall.NewContract(p.Address(), p.Abi).Call("stored_rates"))
}
