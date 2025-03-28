package ambient

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/croc"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
)

type ambientProtocol struct {
	protocol.BaseStatefulProtocol[ambientState]

	base  token.Token
	quote token.Token
	index *big.Int
	pool  croc.PoolSpecsPool
	hash  common.Hash
	tick  *big.Int
}

func (p *ambientProtocol) NormalizeState(raw any, blockNumber uint64) any {
	defer func() {
		p.tick = nil // clear the tick after normalization
	}()

	raws := raw.([]any)
	var s ambientState
	abi.ConvertType(raws[0], &s.Curve)
	s.Hash = p.hash

	tick := Tick(p.tick.Int64())

	raws = raws[1:]
	s.Terminus = make(map[int16]*big.Int)
	low, high := p.terminusRange(tick)
	for i, raw := range raws {
		if v := raw.(*big.Int); v.Cmp(constants.BigZero) != 0 && i <= int(high)-int(low) {
			s.Terminus[low+int16(i)] = raw.(*big.Int)
		}
	}

	raws = raws[int(high-low)+1:]
	s.Mezzanine = make(map[int8]*big.Int)
	low8, high8 := p.mezzanineRange(tick)
	for i, raw := range raws {
		if v := raw.(*big.Int); v.Cmp(constants.BigZero) != 0 && i <= int(high8)-int(low8) {
			s.Mezzanine[low8+int8(i)] = raw.(*big.Int)
		}
	}

	raws = raws[int(high8-low8)+1:]
	s.Levels = make(map[int]bookLevel)
	low24, high24 := p.levelRange(int(tick))
	size := int(p.pool.TickSize)
	for i, raw := range raws {
		if v := raw.(*big.Int); v.Cmp(constants.BigZero) != 0 && i <= high24-low24 {
			s.Levels[low24+size*i] = toBookLevel(v)
		}
	}

	s.LowestTick = low24
	s.HighestTick = high24
	s.FeeRate = p.pool.FeeRate
	s.ProtocolTake = p.pool.ProtocolTake
	return &s
}

func (p *ambientProtocol) Calls() []*multicall.ContractCall {
	if p.tick == nil || p.pool.Schema == 0 {
		return nil
	}
	f := p.Factory().(*AmbientProtocolFactory)
	query := multicall.NewContract(f.Address, f.Abi)
	dex := multicall.NewContract(f.dex, abis.Get(croc.CrocSwapDexABI))
	calls := []*multicall.ContractCall{
		query.Call("queryCurve", ambientToken(p.base), ambientToken(p.quote), p.index),
	}

	tick := Tick(p.tick.Int64())
	for low, high := p.terminusRange(tick); low <= high; low++ {
		calls = append(calls, dex.Call("readSlot", p.terminusSlot(low)))
	}
	for low, high := p.mezzanineRange(tick); low <= high; low++ {
		calls = append(calls, dex.Call("readSlot", p.mezzanineSlot(low)))
	}
	for low, high := p.levelRange(int(tick)); low <= high; low += int(p.pool.TickSize) {
		calls = append(calls, dex.Call("readSlot", p.levelSlot(low)))
	}
	return calls
}

func (p *ambientProtocol) terminusRange(tick Tick) (low, high int16) {
	var limit int16 = 128
	key := tick.mezzanineKey()
	if low = key - limit; low > key {
		low = math.MinInt16
	}
	if high = key + limit; high < key {
		high = math.MaxInt16
	}
	return
}

func (p *ambientProtocol) terminusSlot(key int16) *big.Int {
	slot := crypto.Keccak256Hash(abis.Encode(
		[]abi.Type{abis.Bytes32Type, abis.Uint256Type},
		crypto.Keccak256Hash(abis.EncodePacked(
			p.hash[:],
			math.PaddedBigBytes(big.NewInt(int64(key)), 2),
		)),
		big.NewInt(65543),
	))
	return slot.Big()
}

func (p *ambientProtocol) mezzanineRange(tick Tick) (low, high int8) {
	var limit int8 = 2
	key := tick.lobbyKey()
	if low = key - limit; low > key {
		low = math.MinInt8
	}
	if high = key + limit; high < key {
		high = math.MaxInt8
	}
	return
}

func (p *ambientProtocol) mezzanineSlot(key int8) *big.Int {
	slot := crypto.Keccak256Hash(abis.Encode(
		[]abi.Type{abis.Bytes32Type, abis.Uint256Type},
		crypto.Keccak256Hash(abis.EncodePacked(
			p.hash[:],
			math.PaddedBigBytes(big.NewInt(int64(key)), 1),
		)),
		big.NewInt(65542),
	))
	return slot.Big()
}

func (p *ambientProtocol) levelRange(tick int) (low, high int) {
	size := int(p.pool.TickSize)
	tick = tick / size * size
	var limit int = 2048
	if low = tick - limit*size; low < minTick {
		low = minTick
	}
	if high = tick + limit*size; high > maxTick {
		high = maxTick
	}
	return
}

func (p *ambientProtocol) levelSlot(tick int) *big.Int {
	slot := crypto.Keccak256Hash(abis.Encode(
		[]abi.Type{abis.Bytes32Type, abis.Uint256Type},
		crypto.Keccak256Hash(abis.EncodePacked(
			p.hash[:],
			math.PaddedBigBytes(big.NewInt(int64(tick)), 3), // int24
		)),
		big.NewInt(65538),
	))
	return slot.Big()
}

func (p *ambientProtocol) Supports(t token.Token) bool {
	return p.base.Equals(t) || p.quote.Equals(t)
}

func (p *ambientProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 180_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := state.compute(from.Equals(p.base), input)
		return output, gas, nil
	}
}

func (p *ambientProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	abi := abis.Get(croc.CrocSwapDexABI)
	var data []byte
	if from.Equals(p.base) {
		data, _ = abi.Pack(
			"swap",
			ambientToken(p.base),
			ambientToken(p.quote),
			p.index,
			true,
			true,
			amount,
			uint16(0),
			maxSqrtRatio,
			constants.BigZero,
			uint8(0),
		)
	} else {
		data, _ = abi.Pack(
			"swap",
			ambientToken(p.base),
			ambientToken(p.quote),
			p.index,
			false,
			false,
			amount,
			uint16(0),
			minSqrtRatio,
			constants.BigZero,
			uint8(0),
		)
	}
	data, _ = abi.Pack("userCmd", uint16(1), data[4:])

	target := p.Factory().(*AmbientProtocolFactory).dex
	var call openocean.IOpenOceanCallerCallDescription
	if from.Native() {
		call = b.BuildCallWithTargetAndValue(data, target, amount)
	} else {
		call = b.BuildCallWithTarget(data, target)
	}
	bias := big.NewInt(4 + 32*8)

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
}

func (p *ambientProtocol) Identifier() string {
	return p.Factory().(*AmbientProtocolFactory).identifier(p.base, p.quote, p.index)
}

func (p *ambientProtocol) Preflight() bool {
	return p.Invalid()
}

func (p *ambientProtocol) SetPreflight(raw any, blockNumber uint64) {
	raws := raw.([]any)
	p.tick = raws[0].(*big.Int)
	if len(raws) > 1 {
		abi.ConvertType(raws[1], &p.pool)
	}
}

func (p *ambientProtocol) PreflightCalls() []*multicall.ContractCall {
	f := p.Factory().(*AmbientProtocolFactory)
	query := multicall.NewContract(f.Address, f.Abi)
	calls := []*multicall.ContractCall{query.Call("queryCurveTick", ambientToken(p.base), ambientToken(p.quote), p.index)}
	if p.pool.Schema == 0 {
		calls = append(calls, query.Call("queryPoolParams", ambientToken(p.base), ambientToken(p.quote), p.index))
	}
	return calls
}
