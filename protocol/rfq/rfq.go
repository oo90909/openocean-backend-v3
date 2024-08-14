package rfq

import (
	"encoding/json"
	"math/big"
	"sync/atomic"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"github.com/ethereum/go-ethereum/common"
)

const StateDuration = 10 * time.Second

func Normalize(value *big.Int, decimals uint8) *big.Float {
	v := new(big.Float).SetInt(value)
	factor := new(big.Float).SetInt(constants.BigPows[decimals])
	return v.Quo(v, factor)
}

func Denormalize(value *big.Float, decimals uint8) *big.Int {
	v := new(big.Float).Set(value)
	factor := new(big.Float).SetInt(constants.BigPows[decimals])
	r, _ := v.Mul(v, factor).Int(new(big.Int))
	return r
}

type BaseStatefulRfqProtocol[S any] struct {
	protocol.BaseStatefulProtocol[S]
}

func (p *BaseStatefulRfqProtocol[S]) EnsureBaseProtocol(factory protocol.Factory, address common.Address) {
	p.EnsureBaseProtocolWithId(factory, address, address.Hex())
}

func (p *BaseStatefulRfqProtocol[S]) EnsureBaseProtocolWithId(factory protocol.Factory, address common.Address, id string) {
	p.EnsureBaseStatefulProtocol()
	p.BaseProtocol.EnsureBaseProtocolWithId(factory, address, id)
}

func (p *BaseStatefulRfqProtocol[S]) NormalizeState(raw any, blockNumber uint64) any {
	return p.StaleState()
}

func (p *BaseStatefulRfqProtocol[S]) Calls() []*multicall.ContractCall {
	return nil
}

type OffchainState[S any] atomic.Pointer[S]

func (os *OffchainState[S]) Get() *S {
	return (*atomic.Pointer[S])(os).Load()
}

func (os *OffchainState[S]) Set(s *S) {
	(*atomic.Pointer[S])(os).Store(s)
}

func (os *OffchainState[S]) MarshalJSON() ([]byte, error) {
	state := (*atomic.Pointer[S])(os).Load()
	if state == nil {
		return nil, nil
	}
	return json.Marshal(state)
}

func (os *OffchainState[S]) UnmarshalJSON(data []byte) error {
	var state S
	err := json.Unmarshal(data, &state)
	if err != nil {
		return err
	}
	(*atomic.Pointer[S])(os).Store(&state)
	return nil
}

type RfqPauser struct {
	D     time.Duration // default pause duration
	until atomic.Int64
}

func (rp *RfqPauser) Pause() bool {
	return rp.PauseDuration(rp.D)
}

func (rp *RfqPauser) PauseDuration(d time.Duration) bool {
	if config.Master() {
		// the pause state will be passively pushed
		old := rp.until.Load()
		new := time.Now().Add(d).Unix()
		if new > old {
			rp.until.Store(new)
			return true
		}
	}
	return false
}

func (rp *RfqPauser) Paused() bool {
	return time.Now().Unix() <= rp.until.Load()
}

func (rp *RfqPauser) Update(other *RfqPauser) {
	if other != nil {
		rp.until.Store(other.until.Load())
	}
}

func (rp *RfqPauser) MarshalJSON() ([]byte, error) {
	type P struct {
		D     int64 `json:"d"`
		Until int64 `json:"utl"`
	}
	p := &P{D: int64(rp.D), Until: rp.until.Load()}
	return json.Marshal(p)
}

func (rp *RfqPauser) UnmarshalJSON(data []byte) error {
	type P struct {
		D     int64 `json:"d"`
		Until int64 `json:"utl"`
	}
	var p P
	err := json.Unmarshal(data, &p)
	if err != nil {
		return err
	}
	rp.D = time.Duration(p.D)
	rp.until.Store(p.Until)
	return nil
}
