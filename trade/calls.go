package trade

import (
	"bytes"
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
)

var (
	CallDistributionAll    = CallDistribution{}
	CallDistributionSingle = CallDistribution{1, 1}
)

type CallDistribution struct {
	Numerator   uint64
	Denominator uint64
}

func (cd CallDistribution) Encode() *big.Int {
	if cd.Single() {
		r := big.NewInt(1)
		return r.Lsh(r, 128).Add(r, big.NewInt(1))
	}
	r := new(big.Int).SetUint64(cd.Numerator)
	return r.Lsh(r, 128).Add(r, new(big.Int).SetUint64(cd.Denominator))
}

func (cd CallDistribution) All() bool {
	return cd.Numerator == 0 && cd.Denominator == 0
}

func (cd CallDistribution) Single() bool {
	return cd.Numerator == cd.Denominator
}

func (cd CallDistribution) Amount(amount *big.Int) *big.Int {
	result := new(big.Int).Set(amount)
	if cd.Single() {
		return result
	}
	return result.Mul(result, new(big.Int).SetUint64(cd.Numerator)).Div(result, new(big.Int).SetUint64(cd.Denominator))
}

func (cd CallDistribution) mul(other CallDistribution) CallDistribution {
	numerator := cd.Numerator * other.Numerator
	denominator := cd.Denominator * other.Denominator
	d := gcd(denominator, numerator)
	return CallDistribution{Numerator: numerator / d, Denominator: denominator / d}
}

func (cd CallDistribution) sub(other CallDistribution) CallDistribution {
	numerator := cd.Numerator*other.Denominator - other.Numerator*cd.Denominator
	denominator := cd.Denominator * (other.Denominator - other.Numerator)
	d := gcd(denominator, numerator)
	return CallDistribution{Numerator: numerator / d, Denominator: denominator / d}
}

func gcd(x, y uint64) uint64 {
	if y == 0 {
		return x
	}
	return gcd(y, x%y)
}

type DistributedValue[V any] struct {
	Index int
	Part  uint8
	Value V
}

type Distributed[V any] []DistributedValue[V]

func (d Distributed[V]) Distribution() []uint8 {
	result := make([]uint8, len(d))
	for i := range d {
		result[i] = d[i].Part
	}
	return result
}

func (d Distributed[V]) Values() []V {
	values := make([]V, len(d))
	for i := range d {
		values[i] = d[i].Value
	}
	return values
}

func (d Distributed[V]) Range(cb func(index int, part uint8, value V, cd CallDistribution)) {
	for i := range d {
		cd := CallDistributionAll
		if len(d) > 1 {
			cd = d.callDistribution(i)
		}
		cb(d[i].Index, d[i].Part, d[i].Value, cd)
	}
}

func (d Distributed[V]) callDistribution(index int) CallDistribution {
	numerator := d[index].Part
	var denominator uint8
	for i := index; i < len(d); i++ {
		denominator += d[i].Part
	}
	return CallDistribution{Numerator: uint64(numerator), Denominator: uint64(denominator)}
}

type UniswapV2Caller interface {
	DisableUniswapV2Call() bool

	AppendUniswapV2Pool(b *CallsBuilder, from, to token.Token, next any) // next should be []protocol.Protocol, avoid cyclic dependency
}

type UniswapV3Caller interface {
	DisableUniswapV3Call() bool

	AppendUniswapV3Pool(b *CallsBuilder, from, to token.Token, prev, next any) // prev and next should be []protocol.Protocol, avoid cyclic dependency
}

type CallsBuilder struct {
	Request SwapRequest

	// volatile field updated through calls building process
	RouteAmount *big.Int
	Flags       SwapFlags
	SrcReceiver common.Address

	FirstInRoute      bool
	amount            *big.Int
	effectiveInput    *big.Int
	routeDistribution CallDistribution
	distribution      CallDistribution

	calls       []openocean.IOpenOceanCallerCallDescription
	rfqDeadline uint64

	UniswapV2Pools []*big.Int
	UniswapV3Pools []*big.Int

	settled bool
}

func (b *CallsBuilder) SetRouteDistribution(cd CallDistribution) {
	if b.amount == nil {
		b.amount = b.Request.amountWithoutFee()
	}
	b.routeDistribution = cd
	amount := cd.Amount(b.amount)
	b.RouteAmount = amount
	b.amount = new(big.Int).Sub(b.amount, amount)
}

func (b *CallsBuilder) SetDistribution(cd CallDistribution) {
	if b.FirstInRoute {
		if b.routeDistribution.Single() {
			b.distribution = cd
		} else if cd.Single() {
			b.distribution = b.routeDistribution
		} else {
			b.distribution = b.routeDistribution.mul(cd)
			b.routeDistribution = b.routeDistribution.sub(b.distribution)
		}
	} else {
		b.distribution = cd
	}
	b.effectiveInput = cd.Amount(b.RouteAmount)
	b.RouteAmount = new(big.Int).Sub(b.RouteAmount, b.effectiveInput)
}

func (b *CallsBuilder) Distribution() CallDistribution {
	return b.distribution
}

// Effective input of the current building phase, could be deterministic or estimated
func (b *CallsBuilder) EffectiveInput() *big.Int {
	return b.effectiveInput
}

func (b *CallsBuilder) Receiver() common.Address {
	return b.Request.Account // TODO handle caller
}

func (b *CallsBuilder) DstReceiver() common.Address {
	return b.Request.Account
}

func (b *CallsBuilder) SingleAndDirectRoute() (singleRoute bool, directRoute bool) {
	singleRoute = b.routeDistribution.All()
	directRoute = b.directRoute()
	return
}

func (b *CallsBuilder) directRoute() bool {
	return b.FirstInRoute && b.distribution.All() // TODO
}

func (b *CallsBuilder) Settled() {
	if b.settled {
		panic("already settled")
	}
	b.settled = true // TODO gmxV2
}

func (b *CallsBuilder) Settle() *CallsBuilder {
	if !b.settled {
		transfer, bias := b.SafeTransferCall(b.Request.Out, b.DstReceiver(), constants.BigOne)
		b.SingleDistributionCall(b.Request.Out, transfer, bias)
	}
	b.settled = true
	return b
}

func (b *CallsBuilder) Calls() []openocean.IOpenOceanCallerCallDescription {
	return b.calls
}

func (b *CallsBuilder) Append(calls ...openocean.IOpenOceanCallerCallDescription) *CallsBuilder {
	if b.calls == nil {
		b.calls = make([]openocean.IOpenOceanCallerCallDescription, 0, len(calls))
	}
	b.calls = append(b.calls, calls...)
	return b
}

func (b *CallsBuilder) BuildCall(data []byte) openocean.IOpenOceanCallerCallDescription {
	return openocean.IOpenOceanCallerCallDescription{
		Target:   constants.BigZero,
		GasLimit: constants.BigZero,
		Value:    constants.BigZero,
		Data:     data,
	}
}

func (b *CallsBuilder) BuildCallWithTarget(data []byte, target common.Address) openocean.IOpenOceanCallerCallDescription {
	return openocean.IOpenOceanCallerCallDescription{
		Target:   target.Big(),
		GasLimit: constants.BigZero,
		Value:    constants.BigZero,
		Data:     data,
	}
}

func (b *CallsBuilder) BuildCallWithTargetAndValue(data []byte, target common.Address, value *big.Int) openocean.IOpenOceanCallerCallDescription {
	return openocean.IOpenOceanCallerCallDescription{
		Target:   target.Big(),
		GasLimit: constants.BigZero,
		Value:    value,
		Data:     data,
	}
}

func (b *CallsBuilder) SafeTransferCall(t token.Token, receiver common.Address, amount *big.Int) (openocean.IOpenOceanCallerCallDescription, *big.Int) {
	data, _ := abis.CallerAbi.Pack("safeTransfer", t.Address(), receiver, amount)
	return b.BuildCall(data), big.NewInt(4 + 32 + 32)
}

func (b *CallsBuilder) SafeApproveCall(t token.Token, spender common.Address, amount *big.Int) (openocean.IOpenOceanCallerCallDescription, *big.Int) {
	data, _ := abis.CallerAbi.Pack("safeApprove", t.Address(), spender, amount)
	return b.BuildCall(data), big.NewInt(4 + 32 + 32)
}

func (b *CallsBuilder) SingleDistributionCall(t token.Token, call openocean.IOpenOceanCallerCallDescription, bias *big.Int) *CallsBuilder {
	data, _ := abis.CallerAbi.Pack("singleDistributionCall", t.Address(), b.distribution.Encode(), call, bias)
	return b.Append(b.BuildCall(data))
}

func (b *CallsBuilder) MultiDistributionCall(t token.Token, calls []openocean.IOpenOceanCallerCallDescription, biases []*big.Int) *CallsBuilder {
	return b.MultiDistributionCallWith(t, calls, biases, b.distribution)
}

func (b *CallsBuilder) MultiDistributionCallWith(t token.Token, calls []openocean.IOpenOceanCallerCallDescription, biases []*big.Int, distribution CallDistribution) *CallsBuilder {
	data, _ := abis.CallerAbi.Pack("multiDistributionCall", t.Address(), distribution.Encode(), calls, biases)
	return b.Append(b.BuildCall(data))
}

type UniswapV2CallOption struct {
	Frax           bool
	Unwrap         bool
	NoCalldata     bool
	SimpleReserves bool
}

type UniswapV2Fee struct {
	Numerator   *big.Int
	Denominator *big.Int
}

func (b *CallsBuilder) UniswapV2Call(
	pair common.Address,
	from, to token.Token,
	fee UniswapV2Fee,
	receiver common.Address,
	option UniswapV2CallOption,
) openocean.IOpenOceanCallerCallDescription {
	pool := EncodeUniswapV2Pool(pair, from, to, fee, option)
	var data []byte
	if option.Frax {
		data, _ = abis.CallerAbi.Pack("fraxSwap", pool, from.Address(), receiver)
	} else {
		data, _ = abis.CallerAbi.Pack("uniswapV2Swap", pool, from.Address(), receiver)
	}
	return b.BuildCall(data)
}

func EncodeUniswapV2Pool(
	pair common.Address,
	from, to token.Token,
	fee UniswapV2Fee,
	option UniswapV2CallOption,
) *big.Int {
	pool := pair.Big()

	if to.SortsBefore(from) {
		// mask 0x8000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 255))
	}
	if option.Unwrap {
		// mask 0x4000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 254))
	}
	if option.NoCalldata {
		// mask 0x2000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 253))
	}
	if option.SimpleReserves {
		// mask 0x1000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 252))
	}

	f := new(big.Int)
	f = f.Sub(fee.Denominator, fee.Numerator).Mul(f, big.NewInt(1000000000)).Div(f, fee.Denominator)
	pool = pool.Add(pool, f.Lsh(f, 160))

	return pool
}

func (b *CallsBuilder) SolidlyCall(
	pair common.Address,
	from, to token.Token,
	receiver common.Address,
	fee *big.Int,
	simpleReserves bool,
) openocean.IOpenOceanCallerCallDescription {
	pool := encodeSolidlyPool(pair, from, to, fee, simpleReserves)
	data, _ := abis.CallerAbi.Pack("solidlySwap", pool, from.Address(), receiver)
	return b.BuildCall(data)
}

func encodeSolidlyPool(
	pair common.Address,
	from, to token.Token,
	fee *big.Int,
	simpleReserves bool,
) *big.Int {
	pool := pair.Big()

	if to.SortsBefore(from) {
		// mask 0x8000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 255))
	}
	if simpleReserves {
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 248))
	}
	pool = pool.Add(pool, new(big.Int).Lsh(fee, 160))

	return pool
}

func (b *CallsBuilder) UniswapV3Call(
	pool common.Address,
	from, to token.Token,
	fee uint64,
	amount *big.Int,
	receiver common.Address,
	variant int,
) (openocean.IOpenOceanCallerCallDescription, *big.Int) {
	zeroForOne := from.SortsBefore(to)
	zero, one := from.Address(), to.Address()
	if amount.Cmp(constants.BigZero) < 0 { // exact output
		zero, one = one, zero
	}

	// encode path
	path := [][]byte{
		zero.Bytes(),
		math.PaddedBigBytes(big.NewInt(int64(fee)), 3),
		one.Bytes(),
		math.PaddedBigBytes(big.NewInt(int64(variant)), 3),
	}

	data, _ := abis.CallerAbi.Pack("uniswapV3Swap", pool, zeroForOne, amount, receiver, bytes.Join(path, nil))
	return b.BuildCall(data), big.NewInt(4 + 32*2)
}

func EncodeUniswapV3Pool(pair common.Address, zeroForOne, wrap, unwrap bool) *big.Int {
	pool := pair.Big()
	if !zeroForOne {
		// mask 0x8000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 255))
	}
	if wrap {
		// mask 0x4000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 254))
	}
	if unwrap {
		// mask 0x2000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 253))
	}
	return pool
}

func (b *CallsBuilder) KyberSwapCall(pool common.Address, from, to token.Token, receiver common.Address) openocean.IOpenOceanCallerCallDescription {
	data, _ := abis.CallerAbi.Pack("dmmSwap", pool, from.Address(), to.Address(), receiver)
	return b.BuildCall(data)
}

func (b *CallsBuilder) KyberElasticCall(
	pool common.Address,
	from, to token.Token,
	fee uint64,
	amount *big.Int,
	receiver common.Address,
	variant int,
) (openocean.IOpenOceanCallerCallDescription, *big.Int) {
	zeroForOne := from.SortsBefore(to)
	zero, one := from.Address(), to.Address()
	if amount.Cmp(constants.BigZero) < 0 { // exact output
		zero, one = one, zero
	}

	// encode path
	path := [][]byte{
		zero.Bytes(),
		math.PaddedBigBytes(big.NewInt(int64(fee)), 3),
		one.Bytes(),
	}
	if variant > 0 {
		path = append(path, math.PaddedBigBytes(big.NewInt(int64(variant)), 3))
	}

	data, _ := abis.CallerAbi.Pack("kyberElasticSwap", pool, zeroForOne, amount, receiver, bytes.Join(path, nil))
	return b.BuildCall(data), big.NewInt(4 + 32*2)
}

func (b *CallsBuilder) MaverickCall(factory, pool common.Address, from, to token.Token, amount *big.Int, receiver common.Address) (openocean.IOpenOceanCallerCallDescription, *big.Int) {
	zeroForOne := from.SortsBefore(to)
	zero, one := from.Address(), to.Address()
	if amount.Cmp(constants.BigZero) < 0 { // exact output
		zero, one = one, zero
	}

	// encode path
	path := [][]byte{
		factory.Bytes(),
		zero.Bytes(),
		one.Bytes(),
	}

	data, _ := abis.CallerAbi.Pack("maverickV1Swap", pool, zeroForOne, amount, receiver, bytes.Join(path, nil))
	return b.BuildCall(data), big.NewInt(4 + 32*2)
}

func (b *CallsBuilder) RfqDeadline() uint64 {
	return b.rfqDeadline
}

func (b *CallsBuilder) SetRfqDeadline(rfqDeadline uint64) {
	if b.rfqDeadline == 0 || b.rfqDeadline > rfqDeadline {
		b.rfqDeadline = rfqDeadline
	}
}
