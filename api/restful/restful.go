package restful

import (
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"backend.v3/api"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/registrar"
	"backend.v3/route"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/swap"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
)

func GinEngine() *gin.Engine {
	r := gin.Default()
	version := r.Group(fmt.Sprintf("/%s/:chainId", api.Version))
	{
		version.GET("/dex", dex)
		version.GET("/quote", quote)
	}
	return r
}

func dex(c *gin.Context) {
	chainId, err := chain.ParseChainId(c.Param("chainId"))
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
	} else {
		c.JSON(http.StatusOK, api.ShowableDexes(chainId))
	}
}

func quote(c *gin.Context) {
	request, err := buildQuoteRequest(c)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
	}
	// lazily register protocol factories
	registrar.RegisterFactories(request.ChainId)
	b := &swap.QuoteBuilder{Request: request}
	b.Build(protocol.ContextOfChain(request.ChainId))

	quote := trade.Quote{
		In: trade.Token{
			Address:  request.In.Address().Hex(),
			Decimals: request.In.Decimals(),
			Symbol:   request.In.Symbol(),
			Name:     request.In.Name(),
		},
		Out: trade.Token{
			Address:  request.Out.Address().Hex(),
			Decimals: request.Out.Decimals(),
			Symbol:   request.Out.Symbol(),
			Name:     request.Out.Name(),
		},
		Input:        request.Amount.String(),
		Output:       b.Output().String(),
		EstimatedGas: b.EstimatedGas().String(),
		DexOutputs:   api.DexOutputs(request.ChainId, b.ProtocolOutputs()),
	}
	c.JSON(http.StatusOK, quote)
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
