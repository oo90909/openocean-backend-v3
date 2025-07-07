package restful

import (
	goerrors "errors"
	"math/big"
	"net/http"

	"backend.v3/api"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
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

func handleMultiSwap(c *gin.Context, wp *workerpool.WorkerPool) {
	request, err := buildCompositeSwapRequests(c)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	// lazily register protocol factories
	registrar.RegisterFactories(request.ChainId)
	b := &swap.CompositeSwapBuilder{Request: request}
	ch := make(chan *trade.MultiSwap)

	wp.Submit(func() {
		defer func() {
			if r := recover(); r != nil {
				if r := recover(); r != nil {
					config.GlobalLogger().
						WithLevel(zerolog.PanicLevel).
						Str("api", "multi_swap").
						Str("request", c.Request.RequestURI).
						Stack().
						Err(errors.Errorf("%v (recovered)", r)).
						Send()
				}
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
						if r := recover(); r != nil {
							config.GlobalLogger().
								WithLevel(zerolog.PanicLevel).
								Str("api", "multi_swap").
								Str("request", c.Request.RequestURI).
								Stack().
								Err(errors.Errorf("%v (recovered)", r)).
								Send()
						}
					}
					close(ch)
				}()

				// The settle process may require third party api calls
				// so performing in a separate goroutine to release the thread pool
				b.Settle()

				prices := ctx.Oracle().PricesToUsd(append([]token.Token{request.Out}, request.In...)...)
				conf, _ := config.Chain(request.ChainId.Name())
				swap := trade.MultiSwap{
					In: b.In(prices[1:]),
					Out: trade.Token{
						Token: storage.Token{
							Address:  request.Out.Address().Hex(),
							Decimals: request.Out.Decimals(),
							Symbol:   request.Out.Symbol(),
							Name:     request.Out.Name(),
						},
						Price: prices[0],
					},
					From:     request.Account.Hex(),
					To:       conf.ExchangeContract,
					Swap:     b.Swap(),
					GasPrice: request.GasPrice.String(),
					ChainId:  request.ChainId,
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
	} else {
		c.JSON(http.StatusOK, res)
	}
}

func buildCompositeSwapRequests(c *gin.Context) (request trade.CompositeSwapRequest, err error) {
	request.ChainId, err = chain.ParseChainId(c.Param("chainId"))
	if err != nil {
		return
	}

	var req trade.MultiSwapRequest
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}
	if len(req.In) == 0 {
		err = goerrors.New("empty input tokens")
		return
	}

	tl := token.TokenLocatorOfChain(request.ChainId)
	request.Out, err = tl.Locate(req.Out.Address)
	if err != nil {
		return
	}
	if request.Out == nil {
		err = goerrors.New("can not find input token or output token")
		return
	}
	if trade.DeprecatedToken(request.Out) {
		err = goerrors.New("unsupported input token or output token")
		return
	}

	request.GasPrice = req.GasPrice
	request.Disabled = api.DisabledDexes(request.ChainId, parseDexIndices(req.DisabledDexIds))
	request.DeepLevel = 2
	request.Connectors = route.DefaultConnectors(request.ChainId)
	request.Flags = request.Flags.Set(trade.DisableRfqProtocols)

	conf, _ := config.Chain(request.ChainId.Name())
	request.Caller = common.HexToAddress(conf.CallerContract)
	request.Account = req.Account

	request.In = make([]token.Token, len(req.In))
	request.Amount = make([]*big.Int, len(req.In))
	request.Slippage = make([]int, len(req.In))
	for i := range req.In {
		request.In[i], err = tl.Locate(req.In[i].Address)
		if err != nil {
			return
		}
		if request.In[i] == nil {
			err = goerrors.New("can not find input token or output token")
			return
		}
		if trade.DeprecatedToken(request.In[i]) {
			err = goerrors.New("unsupported input token or output token")
			return
		}

		amount, ok := new(big.Int).SetString(req.In[i].Amount, 10)
		if !ok || amount.Cmp(constants.BigZero) <= 0 {
			err = goerrors.New("invalid input amount")
			return
		}
		request.Amount[i] = amount

		slippage := req.In[i].Slippage
		if slippage < 1 || slippage > 5000 {
			err = goerrors.New("invalid slippage")
			return
		}
		request.Slippage[i] = slippage
	}
	return
}
