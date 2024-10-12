package restful

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"backend.v3/api"
	"backend.v3/constants/chain"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gammazero/workerpool"
	"github.com/gin-gonic/gin"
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
		flags, _ := strconv.Atoi(c.Query("flags"))
		referrer := common.HexToAddress(c.Query("referrer"))
		c.Set("flags", trade.FlagsOfReferrer(trade.SwapFlags(flags), referrer))
	})
	{
		version.GET("/dex", dexHandler)
		version.GET("/quote", func(c *gin.Context) {
			handleQuote(c, wp)
		})
		version.GET("/swap", func(c *gin.Context) {
			handleSwap(c, wp)
		})
		version.POST("/multi_swap", func(c *gin.Context) {
			handleMultiSwap(c, wp)
		})
		version.GET("/permit2", permit2Handler)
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
