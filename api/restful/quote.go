package restful

import (
	goerrors "errors"
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"backend.v3/api"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/registrar"
	"backend.v3/route"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/swap"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gammazero/workerpool"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

func handleQuote(c *gin.Context, wp *workerpool.WorkerPool) {
	request, err := buildQuoteRequest(c)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	// lazily register protocol factories
	registrar.RegisterFactories(request.ChainId)
	b := &swap.QuoteBuilder{Request: request}
	ch := make(chan *trade.Quote)

	wp.Submit(func() {
		defer func() {
			if r := recover(); r != nil {
				config.GlobalLogger().
					WithLevel(zerolog.PanicLevel).
					Str("api", "quote").
					Str("request", c.Request.RequestURI).
					Stack().
					Err(errors.Errorf("%v (recovered)", r)).
					Send()
			}
			close(ch)
		}()

		ctx := protocol.ContextOfChain(request.ChainId)
		b.Build(ctx)

		if !config.Syncer() {
			path := b.Path()
			prices := ctx.Oracle().PricesToUsd(request.In, request.Out)
			conf, _ := config.Chain(request.ChainId.Name())
			quote := trade.Quote{
				In: trade.Token{
					Token: storage.Token{
						Address:  request.In.Hex(),
						Decimals: request.In.Decimals(),
						Symbol:   request.In.Symbol(),
						Name:     request.In.Name(),
					},
					Price: prices[0],
				},
				Out: trade.Token{
					Token: storage.Token{
						Address:  request.Out.Hex(),
						Decimals: request.Out.Decimals(),
						Symbol:   request.Out.Symbol(),
						Name:     request.Out.Name(),
					},
					Price: prices[1],
				},
				Input:        request.Amount.String(),
				Output:       b.Output.String(),
				EstimatedGas: b.EstimatedGas().String(),
				DexOutputs:   api.DexOutputs(request.ChainId, b.ProtocolOutputs()),
				Path:         &path,
				Exchange:     &conf.ExchangeContract,
			}
			ch <- &quote
		}
	})

	res := <-ch
	if res == nil {
		if config.Syncer() {
			c.Status(http.StatusOK)
		} else {
			c.AbortWithStatus(http.StatusInternalServerError)
		}
	} else {
		c.JSON(http.StatusOK, res)
	}
}

func buildQuoteRequest(c *gin.Context) (request trade.QuoteRequest, err error) {
	request.ChainId, err = chain.ParseChainId(c.Param("chainId"))
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(request.ChainId)
	request.In, err = tl.Locate(common.HexToAddress(c.Query("inTokenAddress")))
	if err != nil {
		return
	}
	request.Out, err = tl.Locate(common.HexToAddress(c.Query("outTokenAddress")))
	if err != nil {
		return
	}
	if request.In == nil || request.Out == nil {
		err = goerrors.New("can not find input token or output token")
		return
	}
	if trade.DeprecatedToken(request.In) || trade.DeprecatedToken(request.Out) {
		err = goerrors.New("unsupported input token or output token")
		return
	}
	if request.In.Equals(request.Out) {
		err = goerrors.New("identical input token and output token")
		return
	}

	amount, ok := new(big.Int).SetString(c.Query("amount"), 10)
	if !ok || amount.Sign() <= 0 {
		err = goerrors.New("invalid input amount")
		return
	}
	request.Amount = amount

	gasPrice, ok := new(big.Int).SetString(c.Query("gasPrice"), 10)
	if !ok || gasPrice.Sign() <= 0 {
		err = goerrors.New("invalid gas price")
		return
	}
	request.GasPrice = gasPrice

	enabledIndices := parseDexIndices(c.Query("enabledDexIds"))
	if len(enabledIndices) > 0 {
		request.Disabled = api.DisabledDexesWithEnabled(request.ChainId, enabledIndices)
	} else {
		disabledIndices := parseDexIndices(c.Query("disabledDexIds"))
		request.Disabled = api.DisabledDexes(request.ChainId, disabledIndices)
	}

	deepLevel, e := strconv.Atoi(c.Query("deepLevel"))
	if e != nil || deepLevel > 2 {
		deepLevel = 2 // TODO configurable
	}
	request.DeepLevel = uint8(deepLevel)

	request.Referrer = common.HexToAddress(c.Query("referrer"))
	request.ReferrerFee, _ = strconv.Atoi(c.Query("referrerFee"))
	if request.ReferrerFee > 1000 { // TODO max referrer fee
		err = goerrors.New("invalid referrer fee")
		return
	}
	request.ReferrerFeeShare, _ = strconv.Atoi(c.Query("referrerFeeShare"))

	q := c.Query("connectors")
	if q != "" {
		connectors := strings.Split(c.Query("connectors"), ",")
		if len(connectors) > config.MaxConnectors() {
			err = goerrors.New("too many connectors")
			return
		}
		tokens := make([]common.Address, 0, len(connectors))
		for _, c := range connectors {
			t := common.HexToAddress(c)
			if t != constants.ZeroAddress {
				tokens = append(tokens, t)
			}
		}
		request.Connectors = route.CustomizedConnectors(request.ChainId, tokens)
	} else {
		connectors := trade.ConnectorsOfReferrer(request.ChainId, request.Referrer)
		request.Connectors = route.CustomizedConnectors(request.ChainId, connectors)
	}

	request.Flags = c.MustGet("flags").(trade.SwapFlags)
	disableRfq := c.Query("disableRfq")
	if len(disableRfq) > 0 && strings.ToLower(strings.TrimSpace(disableRfq)) != "false" {
		request.Flags = request.Flags.Set(trade.DisableRfqProtocols)
	}
	request.EnsureGmxV2()

	if request.Flags.IsSet(trade.EnableArbitrage) {
		request.Flags = request.Flags.Set(
			trade.DisableSlippageCollection,
			trade.DisableGasOptimization,
			trade.DisableTradingFee,
			trade.DisableSlippageThreshold,
			trade.DisableDirectRoute,
			trade.DisableEffectiveInput,
		)
	}

	if !request.Flags.IsSet(trade.DisableTradingFee) {
		request.Fee, _ = strconv.Atoi(c.Query("fee"))
		if request.Fee > 10000 {
			err = goerrors.New("invalid fee")
			return
		} else if request.Fee < 0 {
			request.Fee = 0
		}
	}

	if request.Flags.IsSet(trade.StableDexesOnly) {
		stableIndices := api.StableDexRegistryOfChain(request.ChainId).StableDexIndices()
		if len(stableIndices) > 0 {
			// in case the stable dex list is empty, do not filter anything
			disabled := api.DisabledDexesWithStable(request.ChainId, stableIndices)
			// if enabledIndices is set, get the intersection set, otherwise get the union set
			if len(enabledIndices) > 0 {
				request.Disabled = request.Disabled.Intersect(disabled)
			} else {
				disabled.Range(func(value name.ProtocolName) bool {
					request.Disabled.Add(value)
					return true
				})
			}
		}
	}

	if degenPool, ok := c.Get("degenPool"); ok {
		request.Flags = request.Flags.Set(trade.EnableDegen)
		request.DegenPool = degenPool.(set.Set[string])
	}

	return
}
