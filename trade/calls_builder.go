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

type UniswapV2Caller interface {
	DisableUniswapV2Call() bool

	AppendUniswapV2Pool(b *CallsBuilder, from, to token.Token, next any) // next should be []protocol.Protocol, avoid cyclic dependency
}

type UniswapV3Caller interface {
	DisableUniswapV3Call() bool

	AppendUniswapV3Pool(b *CallsBuilder, from, to token.Token, prev, next any) // prev and next should be []protocol.Protocol, avoid cyclic dependency
}

type Settlement struct {
	Output       *big.Int
	CollectRatio int            // slippage collection ratio
	Collector    common.Address // slippage collector
	Fee          *big.Int       // referrer fee
	FeeShare     *big.Int       // referrer fee share
}

type CallsBuilder struct {
	Request     SwapRequest
	Amount      *big.Int
	Flags       SwapFlags
	SrcReceiver common.Address

	// volatile field updated through calls building process
	RouteAmount       *big.Int
	Direct            bool
	FirstInRoute      bool
	effectiveInput    *big.Int
	routeDistribution CallDistribution
	distribution      CallDistribution

	calls       []openocean.IOpenOceanCallerCallDescription
	rfqDeadline uint64

	UniswapV2Pools []*big.Int
	UniswapV3Pools []*big.Int

	GmxFee *big.Int // GmxV2 fee, non nil value means path via GmxV2

	settled bool
}

func (b *CallsBuilder) SetRouteDistribution(cd CallDistribution) {
	b.routeDistribution = cd
	amount := cd.Amount(b.Amount)
	b.RouteAmount = amount // TODO maybe useless
	// b.Amount = new(big.Int).Sub(b.Amount, amount)
}

func (b *CallsBuilder) SetDistribution(cd CallDistribution) {
	if b.Direct {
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
	if b.Direct {
		if !b.Flags.IsSet(ForceNextDirect) {
			// fixed for Metis' silent native wrapper
			b.effectiveInput = b.distribution.Amount(b.Amount)
			b.Amount = new(big.Int).Sub(b.Amount, b.effectiveInput)
		}
	} else {
		b.effectiveInput = cd.Amount(b.RouteAmount)
		b.RouteAmount = new(big.Int).Sub(b.RouteAmount, b.effectiveInput)
	}
}

func (b *CallsBuilder) Distribution() CallDistribution {
	return b.distribution
}

// Effective input of the current building phase, could be deterministic or estimated
func (b *CallsBuilder) EffectiveInput() *big.Int {
	return b.effectiveInput
}

func (b *CallsBuilder) Receiver() common.Address {
	if !b.Flags.IsSet(DisableSlippageCollection) && b.GmxFee == nil {
		return b.Request.Caller
	}
	return b.Request.Account // TODO gmxV2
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
	return !b.Flags.IsSet(DisableDirectRoute) && b.Direct && b.routeDistribution.All() && b.distribution.All()
}

func (b *CallsBuilder) Settled() {
	if b.settled {
		panic("already settled")
	}
	b.settled = b.Flags.IsSet(DisableSlippageCollection)
}

func (b *CallsBuilder) Settle(s Settlement) *CallsBuilder {
	defer func() {
		b.settled = true
	}()

	if b.GmxFee == nil {
		if b.Request.ReferrerFee > 0 {
			if s.Fee != nil && s.Fee.Sign() > 0 {
				call, _ := b.SafeTransferCall(b.Request.In, b.Request.Referrer, s.Fee)
				b.calls = append([]openocean.IOpenOceanCallerCallDescription{call}, b.calls...)
			}
			if s.FeeShare != nil && s.FeeShare.Sign() > 0 {
				call, _ := b.SafeTransferCall(b.Request.In, constants.FeeCollector, s.FeeShare)
				b.calls = append([]openocean.IOpenOceanCallerCallDescription{call}, b.calls...)
			}
		}

		if !b.settled {
			// slippage collection
			if !b.Flags.IsSet(DisableSlippageCollection) {
				amount := big.NewInt(int64(s.CollectRatio))
				amount = amount.Lsh(amount, 240).Add(amount, s.Output)
				data, _ := abis.CallerAbi.Pack("collectSlippage", b.Request.Out.Address(), s.Collector, amount)
				b.Append(b.BuildCall(data))
			}

			transfer, bias := b.SafeTransferCall(b.Request.Out, b.DstReceiver(), constants.BigOne)
			b.SingleDistributionCall(b.Request.Out, transfer, bias) // the last distribution is alwasy single
		}
	}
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
	return b.SingleDistributionCallWith(t, call, bias, b.distribution)
}

func (b *CallsBuilder) SingleDistributionCallWith(t token.Token, call openocean.IOpenOceanCallerCallDescription, bias *big.Int, distribution CallDistribution) *CallsBuilder {
	data, _ := abis.CallerAbi.Pack("singleDistributionCall", t.Address(), distribution.Encode(), call, bias)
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
	FeeOnTransfer  bool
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
	if option.FeeOnTransfer {
		// mask 0x0800000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 251))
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
	variant int,
) openocean.IOpenOceanCallerCallDescription {
	pool := encodeSolidlyPool(pair, from, to, fee, variant)
	data, _ := abis.CallerAbi.Pack("solidlySwap", pool, from.Address(), receiver)
	return b.BuildCall(data)
}

func encodeSolidlyPool(
	pair common.Address,
	from, to token.Token,
	fee *big.Int,
	variant int,
) *big.Int {
	pool := pair.Big()

	if to.SortsBefore(from) {
		// mask 0x8000000000000000000000000000000000000000000000000000000000000000
		pool = pool.Add(pool, new(big.Int).Lsh(constants.BigOne, 255))
	}
	if variant == 0 {
		pool = pool.Add(pool, new(big.Int).Lsh(fee, 160))
	} else {
		pool = pool.Add(pool, new(big.Int).Lsh(big.NewInt(int64(variant)), 248))
	}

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
	if amount.Sign() < 0 { // exact output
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
	if amount.Sign() < 0 { // exact output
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
	if amount.Sign() < 0 { // exact output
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

func (b *CallsBuilder) IzumiCall(factory, pool common.Address, from, to token.Token, fee uint64, amount *big.Int, receiver common.Address) (openocean.IOpenOceanCallerCallDescription, *big.Int) {
	zeroForOne := from.SortsBefore(to)
	zero, one := from.Address(), to.Address()
	if amount.Sign() < 0 { // exact output
		zero, one = one, zero
	}

	// encode path
	path := [][]byte{
		factory.Bytes(),
		zero.Bytes(),
		math.PaddedBigBytes(big.NewInt(int64(fee)), 3),
		one.Bytes(),
	}

	data, _ := abis.CallerAbi.Pack("izumiSwap", pool, zeroForOne, amount, receiver, bytes.Join(path, nil))
	return b.BuildCall(data), big.NewInt(4 + 32*2)
}

func (b *CallsBuilder) Permit2ApproveCalls(t token.Token, spender common.Address, amount *big.Int) (call [2]openocean.IOpenOceanCallerCallDescription, bias [2]*big.Int) {
	return b.Permit2ApproveCallsWith(t, spender, amount, constants.ZeroAddress)
}

func (b *CallsBuilder) Permit2ApproveCallsWith(t token.Token, spender common.Address, amount *big.Int, permit2 common.Address) (call [2]openocean.IOpenOceanCallerCallDescription, bias [2]*big.Int) {
	if permit2 == constants.ZeroAddress {
		permit2 = b.Request.ChainId.Permit2()
	}
	call[0], bias[0] = b.SafeApproveCall(t, permit2, amount)
	data, _ := abis.Permit2Abi.Pack("approve", t.Address(), spender, amount, constants.BigZero)
	call[1], bias[1] = b.BuildCallWithTarget(data, permit2), big.NewInt(4+32+32)
	return
}
