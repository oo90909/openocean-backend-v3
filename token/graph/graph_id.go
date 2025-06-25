package graph

import (
	_ "embed"
	"fmt"
	"strconv"

	"backend.v3/constants/chain"
	"backend.v3/pkg/rdb"
	"backend.v3/token"
)

//go:embed graph_id.lua
var script string

var scriptHash string

type GraphIder interface {
	GraphId() int64
}

type GraphIdSetter interface {
	SetGraphId(int64)
}

type GraphId interface {
	GraphIder
	GraphIdSetter
}

func GraphIdHook(t token.Token) token.Token {
	chainId := t.ChainId()
	if gid, ok := t.(GraphId); ok {
		if gid.GraphId() > 0 {
			return t
		}
		value, err := rdb.ExecuteScript(scriptHash, []string{
			TokenIdsHashKey(chainId),
			TokenIdGeneratorKey(chainId),
		}, t.Address().Hex())
		if err != nil {
			l := chainId.Logger().With().Str("scope", "GraphIdHook").Logger()
			l.Error().Stringer("address", t.Address()).Err(err).Msg("failed to generate token graph id")
			return t
		}

		id, ok := value.(int64)
		if !ok {
			v, _ := strconv.Atoi(value.(string))
			id = int64(v)
		}
		gid.SetGraphId(id)
	}
	return t
}

func init() {
	hash, err := rdb.ScriptLoad(script)
	if err != nil {
		panic(err)
	}
	scriptHash = hash
}

func TokenIdsHashKey(chainId chain.ChainId) string {
	return fmt.Sprintf("token:%d:ids", chainId)
}

func TokenIdGeneratorKey(chainId chain.ChainId) string {
	return fmt.Sprintf("token:%d:id", chainId)
}
