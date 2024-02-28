package restful

import (
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"runtime/debug"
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
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/gammazero/workerpool"
	"github.com/gin-gonic/gin"
)

func GinEngine(wp *workerpool.WorkerPool) *gin.Engine {
	r := gin.Default()
	version := r.Group(fmt.Sprintf("/%s/:chainId", api.Version))
	{
		version.GET("/dex", dexHandler)
		version.GET("/quote", func(c *gin.Context) {
			handleQuote(c, wp)
		})
		version.GET("/swap", func(c *gin.Context) {
			handleSwap(c, wp)
		})
	}
	return r
}

func dexHandler(c *gin.Context) {
	chainId, err := chain.ParseChainId(c.Param("chainId"))
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
	} else {
		c.JSON(http.StatusOK, api.ShowableDexes(chainId))
	}
}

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
				// TODO logging recover reason
				fmt.Println("restful.handlQuote", r)
				fmt.Println(string(debug.Stack()))
			}
			close(ch)
		}()

		b.Build(protocol.ContextOfChain(request.ChainId))
		path := b.Path()
		quote := trade.Quote{
			In: storage.Token{
				Address:  request.In.Address().Hex(),
				Decimals: request.In.Decimals(),
				Symbol:   request.In.Symbol(),
				Name:     request.In.Name(),
			},
			Out: storage.Token{
				Address:  request.Out.Address().Hex(),
				Decimals: request.Out.Decimals(),
				Symbol:   request.Out.Symbol(),
				Name:     request.Out.Name(),
			},
			Input:        request.Amount.String(),
			Output:       b.Output().String(),
			EstimatedGas: b.EstimatedGas().String(),
			DexOutputs:   api.DexOutputs(request.ChainId, b.ProtocolOutputs()),
			Path:         &path,
		}
		ch <- &quote
	})

	res := <-ch
	if res == nil {
		c.AbortWithStatus(http.StatusInternalServerError)
	} else {
		c.JSON(http.StatusOK, res)
	}
}

func buildQuoteRequest(c *gin.Context) (request trade.QuoteRequest, err error) {
	chainId, err := chain.ParseChainId(c.Param("chainId"))
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(chainId)
	in, err := tl.Locate(common.HexToAddress(c.Query("inTokenAddress")))
	if err != nil {
		return
	}
	out, err := tl.Locate(common.HexToAddress(c.Query("outTokenAddress")))
	if err != nil {
		return
	}
	if in == nil || out == nil {
		err = errors.New("can not find input token or output token")
		return
	}
	if trade.DeprecatedToken(in) || trade.DeprecatedToken(out) {
		err = errors.New("unsupported input token or output token")
		return
	}

	amount, ok := new(big.Int).SetString(c.Query("amount"), 10)
	if !ok || amount.Cmp(constants.BigZero) <= 0 {
		err = errors.New("invalid input amount")
		return
	}
	gasPrice, ok := new(big.Int).SetString(c.Query("gasPrice"), 10)
	if !ok || gasPrice.Cmp(constants.BigZero) <= 0 {
		err = errors.New("invalid gas price")
		return
	}

	var disabled set.Set[name.ProtocolName]
	enabledIndices := parseDexIndices(c.Query("enabledDexIds"))
	if len(enabledIndices) > 0 {
		disabled = api.DisabledDexesWithEnabled(chainId, enabledIndices)
	} else {
		disabledIndices := parseDexIndices(c.Query("disabledDexIds"))
		disabled = api.DisabledDexes(chainId, disabledIndices)
	}

	deepLevel, e := strconv.Atoi(c.Query("deepLevel"))
	if e != nil {
		deepLevel = 2 // TODO configurable
	}

	// TODO referrer and referrerFee
	connectors := route.DefaultConnectorsOfChain(chainId)

	flags, _ := strconv.Atoi(c.Query("flags"))

	request.ChainId = chainId
	request.In = in
	request.Out = out
	request.Amount = amount
	request.GasPrice = gasPrice
	request.Disabled = disabled
	request.DeepLevel = uint8(deepLevel)
	request.Connectors = connectors
	request.Flags = trade.SwapFlags(flags)

	return
}

func parseDexIndices(value string) []int {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	indices := make([]int, 0, len(parts))
	for _, part := range parts {
		if index, err := strconv.Atoi(part); err == nil {
			indices = append(indices, index)
		}
	}
	return indices
}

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
				// TODO logging recover reason
				fmt.Println("restful.handleSwap", r)
				fmt.Println(string(debug.Stack()))
			}
			close(ch)
		}()

		b.Build(protocol.ContextOfChain(request.ChainId))
		conf, _ := config.Chain(request.ChainId.ConfigPrefix())
		swap := trade.Swap{
			Quote: trade.Quote{
				In: storage.Token{
					Address:  request.In.Address().Hex(),
					Decimals: request.In.Decimals(),
					Symbol:   request.In.Symbol(),
					Name:     request.In.Name(),
				},
				Out: storage.Token{
					Address:  request.Out.Address().Hex(),
					Decimals: request.Out.Decimals(),
					Symbol:   request.Out.Symbol(),
					Name:     request.Out.Name(),
				},
				Input:        request.Amount.String(),
				Output:       b.Output().String(),
				EstimatedGas: b.EstimatedGas().String(),
			},
			MinOutput:   b.MinOutput().String(),
			From:        request.Account.Hex(),
			To:          conf.ExchangeContract,
			Value:       b.Value().String(),
			GasPrice:    request.GasPrice.String(),
			Data:        hexutil.Encode(b.Data()),
			ChainId:     request.ChainId,
			RfqDeadline: b.RfqDeadline,
		}
		ch <- &swap
	})

	res := <-ch
	if res == nil {
		c.AbortWithStatus(http.StatusInternalServerError)
	} else {
		c.JSON(http.StatusOK, res)
	}
}

func buildSwapRequest(c *gin.Context) (request trade.SwapRequest, err error) {
	account := common.HexToAddress(c.Query("account"))
	if account == constants.ZeroAddress {
		err = errors.New("invalid account")
		return
	}
	slippage, _ := strconv.Atoi(c.Query("slippage"))
	if slippage < 1 || slippage > 5000 {
		err = errors.New("invalid slippage")
		return
	}

	request.QuoteRequest, err = buildQuoteRequest(c)
	if err != nil {
		return
	}
	conf, _ := config.Chain(request.ChainId.ConfigPrefix())
	request.Caller = common.HexToAddress(conf.CallerContract)
	request.Account = account
	request.Slippage = slippage
	// TODO priority fee

	return
}
