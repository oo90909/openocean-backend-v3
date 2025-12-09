package restful

import (
	goerrors "errors"
	"math/big"
	"net/http"
	"strconv"

	"backend.v3/api"
	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/registrar"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/swap"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gammazero/workerpool"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

func handleArbitrage(c *gin.Context, wp *workerpool.WorkerPool) {
	request, err := buildArbitrageRequest(c)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	// lazily register protocol factories
	registrar.RegisterFactories(request.ChainId)
	b := &swap.ArbitrageBuilder{Request: request}
	ch := make(chan *trade.Arbitrage)

	wp.Submit(func() {
		defer func() {
			if r := recover(); r != nil {
				config.GlobalLogger().
					WithLevel(zerolog.PanicLevel).
					Str("api", "arbitrage").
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
							Str("api", "arbitrage").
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

				conf, _ := config.Chain(request.ChainId.Name())
				arbitrage := trade.Arbitrage{
					Target: trade.Token{
						Token: storage.Token{
							Address:  request.Target.Hex(),
							Decimals: request.Target.Decimals(),
							Symbol:   request.Target.Symbol(),
							Name:     request.Target.Name(),
						},
					},
					Pivot: trade.Token{
						Token: storage.Token{
							Address:  request.Pivot.Hex(),
							Decimals: request.Pivot.Decimals(),
							Symbol:   request.Pivot.Symbol(),
							Name:     request.Pivot.Name(),
						},
					},
					Input:        request.Amount.String(),
					Output:       b.Output.String(),
					EstimatedGas: b.EstimatedGas().String(),
					Routes:       b.Routes(),
					From:         request.Account.Hex(),
					To:           conf.ArbitrageContract,
					Value:        b.Value().String(),
					GasPrice:     request.GasPrice.String(),
					Data:         hexutil.Encode(b.Data()),
					ChainId:      request.ChainId,
				}
				ch <- &arbitrage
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

func buildArbitrageRequest(c *gin.Context) (request trade.ArbitrageRequest, err error) {
	request.ChainId, err = chain.ParseChainId(c.Param("chainId"))
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(request.ChainId)
	request.Target, err = tl.Locate(common.HexToAddress(c.Query("target")))
	if err != nil {
		return
	}
	request.Pivot, err = tl.Locate(common.HexToAddress(c.Query("pivot")))
	if err != nil {
		return
	}
	if request.Target == nil || request.Pivot == nil {
		err = goerrors.New("can not find target token or pivot token")
		return
	}
	if trade.DeprecatedToken(request.Target) || trade.DeprecatedToken(request.Pivot) {
		err = goerrors.New("unsupported target token or pivot token")
		return
	}
	if request.Target.Equals(request.Pivot) {
		err = goerrors.New("identical target token and pivot token")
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

	deepLevel, _ := strconv.Atoi(c.Query("deepLevel"))
	request.DeepLevel = uint8(deepLevel)

	conf, _ := config.Chain(request.ChainId.Name())
	request.Caller = common.HexToAddress(conf.CallerContract)
	request.Account = common.HexToAddress(c.Query("account"))

	return
}
