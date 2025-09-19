package restful

import (
	goerrors "errors"
	"math/big"
	"net/http"
	"strconv"

	"backend.v3/api"
	"backend.v3/config"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/registrar"
	"backend.v3/trade"
	"backend.v3/trade/swap"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gammazero/workerpool"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

func handleSwap(c *gin.Context, wp *workerpool.WorkerPool) {
	request, err := buildSwapRequest(c)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	// lazily register protocol factories
	registrar.RegisterFactories(request.ChainId)
	b := &swap.SwapBuilder{Request: request}
	ch := make(chan *trade.Swap)

	wp.Submit(func() {
		defer func() {
			if r := recover(); r != nil {
				config.GlobalLogger().
					WithLevel(zerolog.PanicLevel).
					Str("api", "swap").
					Str("request", c.Request.RequestURI).
					Stack().
					Err(errors.Errorf("%v (recovered)", r)).
					Send()
			}
			if config.Syncer() {
				close(ch)
			}
		}()

		ctx := protocol.ContextOfChain(request.ChainId)
		b.Build(ctx)

		if !config.Syncer() {
			go func() {
				defer func() {
					if r := recover(); r != nil {
						config.GlobalLogger().
							WithLevel(zerolog.PanicLevel).
							Str("api", "swap").
							Str("request", c.Request.RequestURI).
							Stack().
							Err(errors.Errorf("%v (recovered)", r)).
							Send()
					}
					close(ch)
				}()

				// The settle process may require third party api calls
				// so performing in a separate goroutine to release the thread pool
				b.Settle()

				prices := ctx.Oracle().PricesToUsd(request.In, request.Out)
				conf, _ := config.Chain(request.ChainId.Name())
				swap := trade.Swap{
					Quote: trade.Quote{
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
					},
					MinOutput:         b.MinOutput().String(),
					From:              request.Account.Hex(),
					To:                conf.ExchangeContract,
					Value:             b.Value().String(),
					GasPrice:          request.GasPrice.String(),
					Data:              hexutil.Encode(b.Data()),
					ChainId:           request.ChainId,
					RfqDeadline:       b.RfqDeadline,
					BlockNumber:       ctx.LatestBlockNumber(),
					MinOutputTooLarge: b.MinOutput().Cmp(b.Output) > 0,
				}
				if b.GmxFee != nil {
					swap.GmxFee = b.GmxFee.Uint64()
				}
				ch <- &swap
			}()
		}
	})

	res := <-ch
	if res == nil {
		if config.Syncer() {
			c.Status(http.StatusOK)
		} else {
			c.AbortWithStatus(http.StatusInternalServerError)
		}
	} else if res.MinOutputTooLarge {
		c.AbortWithStatus(http.StatusBadRequest)
	} else {
		c.JSON(http.StatusOK, res)
	}
}

func buildSwapRequest(c *gin.Context) (request trade.SwapRequest, err error) {
	request.QuoteRequest, err = buildQuoteRequest(c)
	if err != nil {
		return
	}

	conf, _ := config.Chain(request.ChainId.Name())
	request.Caller = common.HexToAddress(conf.CallerContract)

	request.Account = common.HexToAddress(c.Query("account"))
	request.Slippage, _ = strconv.Atoi(c.Query("slippage"))
	threshold := 5000
	if request.Flags.IsSet(trade.DisableSlippageThreshold) {
		threshold = 10000
	}
	if request.Slippage < 1 || request.Slippage > threshold {
		err = goerrors.New("invalid slippage")
		return
	}

	request.PriorityReferrerFee, _ = strconv.Atoi(c.Query("priorityReferrerFee"))
	priorityDexIds := parseDexIndices(c.Query("priorityDexIds"))
	request.PriorityProtocols = api.PriorityDexes(request.ChainId, priorityDexIds)

	permit := c.DefaultQuery("permit", "0x")
	if permit == "" {
		permit = "0x"
	}
	request.Permit, err = hexutil.Decode(permit)
	if !request.Permit.Valid() {
		err = goerrors.New("invalid permit")
		return
	}

	request.MinAmount, _ = new(big.Int).SetString(c.Query("minOutput"), 10)
	if request.MinAmount != nil && request.MinAmount.Sign() <= 0 {
		err = goerrors.New("invalid min output")
		return
	}

	return
}
