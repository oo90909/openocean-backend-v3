package restful

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"backend.v3/api"
	"backend.v3/constants/chain"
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
