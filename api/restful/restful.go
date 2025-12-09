package restful

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"backend.v3/api"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gammazero/workerpool"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func GinEngine(w, ew io.Writer, wp *workerpool.WorkerPool) *gin.Engine {
	r := gin.New()
	if w != nil {
		r.Use(gin.LoggerWithWriter(w))
	}
	if ew != nil {
		r.Use(gin.RecoveryWithWriter(ew))
	}
	version := r.Group(fmt.Sprintf("/%s/:chainId", api.Version), func(c *gin.Context) {
		if chainId, err := chain.ParseChainId(c.Param("chainId")); err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		} else {
			// eagerly initialize protocol context to apply token hooks
			protocol.ContextOfChain(chainId)
		}

		flags, _ := strconv.Atoi(c.Query("flags"))
		referrer := common.HexToAddress(c.Query("referrer"))
		c.Set("flags", trade.FlagsOfReferrer(trade.SwapFlags(flags), referrer))

		if degenPool := c.GetHeader(trade.DegenPoolHeaderKey); len(degenPool) > 0 {
			pools := set.NewMapSet[string]()
			for _, part := range strings.Split(degenPool, ",") {
				pool := common.HexToAddress(part)
				if pool != constants.ZeroAddress {
					pools.Add(pool.Hex())
				}
			}
			if pools.Size() == 0 {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}
			c.Set("degenPool", pools)
		}
	})
	{
		l := config.GlobalLogger().With().Str("scope", "restful").Logger().Sample(zerolog.Sometimes)
		version.GET("/dex", dexHandler)
		version.GET("/quote", func(c *gin.Context) {
			l.Debug().Str("api", "quote").Int("pending", wp.WaitingQueueSize()).Send()
			handleQuote(c, wp)
		})
		version.GET("/swap", func(c *gin.Context) {
			l.Debug().Str("api", "swap").Int("pending", wp.WaitingQueueSize()).Send()
			handleSwap(c, wp)
		})
		version.POST("/multi_swap", func(c *gin.Context) {
			handleMultiSwap(c, wp)
		})
		version.GET("/permit2", permit2Handler)
	}
	internal := r.Group("/internal/:chainId", func(c *gin.Context) {
		flags, _ := strconv.Atoi(c.Query("flags"))
		referrer := common.HexToAddress(c.Query("referrer"))
		c.Set("flags", trade.FlagsOfReferrer(trade.SwapFlags(flags), referrer))
	})
	{
		internal.GET("/quote_debug", func(c *gin.Context) {
			handleQuoteDebug(c)
		})
	}
	arbitrage := r.Group("/arbitrage/:chainId", func(c *gin.Context) {
		flags, _ := strconv.Atoi(c.Query("flags"))
		referrer := common.HexToAddress(c.Query("referrer"))
		c.Set("flags", trade.FlagsOfReferrer(trade.SwapFlags(flags), referrer))
	})
	{
		arbitrage.GET("", func(c *gin.Context) {
			handleArbitrage(c, wp)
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
