package swap

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/route"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
)

type SwapBuilder struct {
	Request trade.SwapRequest

	pf   *pathFinder
	data []byte

	Output      *big.Int
	RfqDeadline uint64
	GmxFee      *big.Int // GmxV2 fee, non nil value means path via GmxV2
	minOutput   *big.Int
}

func (b *SwapBuilder) Build(ctx protocol.Context) *SwapBuilder {
	amount, _, _ := b.Request.AmountAndFees()
	if b.pf == nil {
		predicate := protocolPredicate(b.Request.Flags)
		partition := route.SubRoutePartition(b.Request.ChainId)
		builders := []route.Builder{}
		if b.Request.Flags.IsSet(trade.EnableDegen) {
			builders = append(builders, route.NewDegenBuilder(b.Request.Disabled, predicate, partition, b.Request.DegenPool))
		} else {
			builders = append(builders, route.NewBuilder(b.Request.Disabled, predicate, partition))
		}
		if b.Request.Flags.IsSet(trade.EnableGmxV2) {
			builders = append(builders, route.NewGmxV2Builder(b.Request.Disabled, predicate, partition, protocol.GmxProtocols(b.Request.ChainId)))
		}
		b.pf = newPathFinder(
			ctx,
			b.Request.In,
			b.Request.Out,
			b.Request.Connectors,
			b.Request.DeepLevel,
			route.RoutePartition(b.Request.ChainId),
			b.Request.GasPrice,
			builders...,
		)
	}
	b.pf = b.pf.ensure()

	if !config.Syncer() {
		b.pf = b.pf.compute(amount, ctx.LatestBlockNumber())
	}
	return b
}

func (b *SwapBuilder) Settle() {
	if b.Output = b.pf.output(); b.Request.Account != constants.ZeroAddress && b.Output.Sign() > 0 {
		amount, fee, feeShare := b.Request.AmountAndFees()
		if b.Request.PriorityReferrerFee > 0 && b.pf.withinProtocols(func(p protocol.Protocol) bool {
			return b.Request.PriorityProtocols.Has(name.ProtocolName(p.Name()))
		}) {
			amount, fee, feeShare = b.Request.AmountAndPriorityFees()
		}

		cb := &trade.CallsBuilder{
			Request:     b.Request,
			Amount:      amount,
			Flags:       b.Request.Flags,
			SrcReceiver: b.Request.Caller,
		}

		// update flags before building process
		if b.Request.ChainId == chain.Metis && b.Request.In.Native() {
			// Metis native token cannot be transferred into pools directly
			cb.Flags = cb.Flags.Set(trade.DisableDirectRoute)
		}
		if fee != nil && fee.Sign() > 0 {
			cb.Flags = cb.Flags.Set(trade.DisableGasOptimization, trade.DisableDirectRoute)
		}
		if b.Request.Account == constants.FeeCollector {
			cb.Flags = cb.Flags.Set(trade.DisableSlippageCollection)
		}
		if cb.Flags.IsSet(trade.DisableSlippageCollection) {
			cb.Flags = cb.Flags.Set(trade.DisableGasOptimization)
		}
		if trade.CoordinateToken(b.Request.Out) {
			cb.Flags = cb.Flags.Set(trade.DisableGasOptimization, trade.DisableSlippageCollection)
		}
		cb = b.pf.buildCalls(cb)

		chargeable := b.pf.tradingFeeChargeable()
		if b.Request.Adjustment != 0 && chargeable {
			adjustment := new(big.Int).Mul(b.Output, big.NewInt(int64(b.Request.Adjustment)))
			b.Output = new(big.Int).Add(b.Output, adjustment.Div(adjustment, big.NewInt(10000))) // TODO larger denominator?
		}

		// settlement
		output := new(big.Int).Set(b.Output) // cache the output without fee
		if b.Request.MinAmount != nil {
			b.minOutput = b.Request.MinAmount // use the user specified min output amount
		} else {
			b.minOutput = b.Request.MinOutput(output) // compute the minimum output with slippage
		}
		s := trade.Settlement{
			Output:    output, // use output without trading fee for settlement
			Collector: constants.FeeCollector,
			Fee:       fee,
			FeeShare:  feeShare,
		}
		if b.Request.Fee > 0 && chargeable {
			fee = new(big.Int).Mul(b.Output, big.NewInt(int64(b.Request.Fee))) // reuse the referrer fee variable
			b.Output = new(big.Int).Sub(b.Output, fee.Div(fee, big.NewInt(10000)))
			if b.Request.MinAmount == nil {
				b.minOutput = b.minOutput.Sub(b.minOutput, fee) // substract fee from minimum output
			}
			s.CollectRatio = b.Request.Fee
		}
		cb.Settle(s)
		b.GmxFee = cb.GmxFee

		if !cb.Flags.IsSet(trade.DisableUniswapV2Caller) {
			pools := make([][32]byte, len(cb.UniswapV2Pools))
			for i, p := range cb.UniswapV2Pools {
				if i == 0 {
					slippage := new(big.Int).SetInt64(int64(b.Request.Slippage))
					p = slippage.Add(p, slippage.Lsh(slippage, 232))
				}
				var pool [32]byte
				copy(pool[:], math.PaddedBigBytes(p, 32))
				pools[i] = pool
			}
			// TODO boba chain
			if b.Request.In.Native() || b.Request.Permit.Empty() {
				b.data, _ = abis.ExchangeAbi.Pack("callUniswapTo",
					uniswapCallerToken(b.Request.In), b.Request.Amount, b.MinOutput(), pools, b.Request.Account,
				)
			} else {
				b.data, _ = abis.ExchangeAbi.Pack("callUniswapToWithPermit",
					b.Request.In.Address(), b.Request.Amount, b.MinOutput(), pools, b.Request.Permit.Normalize(common.BytesToAddress(pools[0][12:])), b.Request.Account,
				)
			}
		} else if !cb.Flags.IsSet(trade.DisableUniswapV3Caller) {
			pools := cb.UniswapV3Pools
			slippage := new(big.Int).SetInt64(int64(b.Request.Slippage))
			pools[0] = slippage.Add(pools[0], slippage.Lsh(slippage, 232))
			if b.Request.In.Native() || b.Request.Permit.Empty() {
				b.data, _ = abis.ExchangeAbi.Pack("uniswapV3SwapTo",
					b.Request.Account, b.Request.Amount, b.MinOutput(), pools,
				)
			} else {
				conf, _ := config.Chain(b.Request.ChainId.Name())
				b.data, _ = abis.ExchangeAbi.Pack("uniswapV3SwapToWithPermit",
					b.Request.Account, b.Request.Amount, b.MinOutput(), pools, b.Request.Permit.Normalize(common.HexToAddress(conf.ExchangeContract)), b.Request.In.Address(),
				)
			}
		} else {
			flags := new(big.Int)
			if !b.Request.In.Native() {
				flags.SetInt64(2) // TODO more flags?
			}

			if b.Request.Adjustment > 0 && b.GmxFee == nil {
				desc := openocean.OpenOceanExchangeSimpleSwapDescription{
					SrcToken:        b.Request.In.Address(),
					DstToken:        b.Request.Out.Address(),
					SrcReceiver:     cb.SrcReceiver,
					DstReceiver:     cb.DstReceiver(),
					Amount:          b.Request.Amount,
					MinReturnAmount: b.MinOutput(),
					Flags:           flags,
					Referrer:        b.Request.Referrer,
					Permit:          b.Request.Permit.Normalize(cb.SrcReceiver), // TODO
				}
				b.data, _ = abis.ExchangeAbi.Pack("simpleSwap", b.Request.Caller, desc, cb.Calls())
			} else {
				desc := openocean.OpenOceanExchangeSwapDescription{
					SrcToken:         b.Request.In.Address(),
					DstToken:         b.Request.Out.Address(),
					SrcReceiver:      cb.SrcReceiver,
					DstReceiver:      cb.DstReceiver(),
					Amount:           b.Request.Amount,
					MinReturnAmount:  b.MinOutput(),
					GuaranteedAmount: b.Output,
					Flags:            flags,
					Referrer:         b.Request.Referrer,
					Permit:           b.Request.Permit.Normalize(cb.SrcReceiver), // TODO
				}

				if b.GmxFee != nil {
					b.data, _ = abis.ExchangeAbi.Pack("swapGmxV2", b.Request.Caller, desc, cb.Calls())
				} else {
					b.data, _ = abis.ExchangeAbi.Pack("swap", b.Request.Caller, desc, cb.Calls())
				}
			}
		}

		b.Output = output // reset the output with fee for api display
		b.RfqDeadline = cb.RfqDeadline()
	}
}

func (b *SwapBuilder) MinOutput() *big.Int {
	if b.GmxFee != nil || b.minOutput == nil {
		return constants.BigZero
	}
	return b.minOutput
}

func (b *SwapBuilder) Value() *big.Int {
	value := new(big.Int)
	if b.Request.In.Native() {
		value.Set(b.Request.Amount)
	}
	return value
}

func (b *SwapBuilder) EstimatedGas() *big.Int {
	return estimatedGas(b.pf)
}

func (b *SwapBuilder) Data() []byte {
	return b.data
}

func uniswapCallerToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}
