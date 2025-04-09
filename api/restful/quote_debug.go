package restful

import (
	"net/http"

	"backend.v3/api"
	"backend.v3/config"
	"backend.v3/constants/chain"
	"backend.v3/pkg/storage"
	"backend.v3/protocol"
	"backend.v3/registrar"
	"backend.v3/state"
	"backend.v3/trade"
	"backend.v3/trade/swap"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

func handleQuoteDebug(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			config.GlobalLogger().
				WithLevel(zerolog.PanicLevel).
				Str("api", "quote_debug").
				Str("request", c.Request.RequestURI).
				Stack().
				Err(errors.Errorf("%v (recovered)", r)).
				Send()
		}
	}()

	request, err := buildQuoteRequest(c)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	// lazily register protocol factories
	registrar.RegisterFactories(request.ChainId)
	b := &swap.QuoteBuilder{Request: request}

	ctx := protocol.ContextOfChain(request.ChainId)
	b.Build(ctx)
	var quote trade.QuoteDebug
	if !config.Syncer() {
		path := b.Path()
		prices := ctx.Oracle().PricesToUsd(request.In, request.Out)
		quote.Quote = trade.Quote{
			In: trade.Token{
				Token: storage.Token{
					Address:  request.In.Address().Hex(),
					Decimals: request.In.Decimals(),
					Symbol:   request.In.Symbol(),
					Name:     request.In.Name(),
				},
				Price: prices[0],
			},
			Out: trade.Token{
				Token: storage.Token{
					Address:  request.Out.Address().Hex(),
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
		}
		quote.States = fetchStatesInRedis(request.ChainId, &path)
	}

	if config.Syncer() {
		c.Status(http.StatusOK)
	} else {
		c.JSON(http.StatusOK, &quote)
	}
}

func fetchStatesInRedis(chainId chain.ChainId, path *trade.Path) map[string]string {
	ids := make([]string, 0)
	for _, r := range path.Routes {
		for _, sr := range r.SubRoutes {
			for _, dex := range sr.Dexes {
				ids = append(ids, dex.Id)
			}
		}
	}
	states := make(map[string]string)
	if values, err := state.RedisCacheOfChain(chainId).GetProtocolStates(ids...); err == nil {
		for i, id := range ids {
			states[id] = values[i].(string)
		}
	}
	return states
}
