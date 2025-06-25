package tax

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/rdb"
	"backend.v3/pkg/slices"
	"backend.v3/token"
	"backend.v3/token/graph"
	"github.com/ethereum/go-ethereum/common"
)

var virtualAgentTokenTaxDenorminator = big.NewInt(10000)

type virtualAgentToken struct {
	token.Token `json:"-"`

	LiquidityPools          []common.Address `json:"lp"`
	TotalBuyTaxBasisPoints  *big.Int         `json:"tbt"`
	BuyTaxBasisPoints       *big.Int         `json:"bt"`
	TotalSellTaxBasisPoints *big.Int         `json:"tst"`
	SellTaxBasisPoints      *big.Int         `json:"st"`
}

func (t *virtualAgentToken) GraphId() int64 {
	return t.Token.(graph.GraphIder).GraphId()
}

func (t *virtualAgentToken) SetGraphId(id int64) {
	t.Token.(graph.GraphIdSetter).SetGraphId(id)
}

func (t *virtualAgentToken) Input(input *big.Int, args TaxTokenArgs) *big.Int {
	if slices.Some(t.LiquidityPools, func(_ int, p common.Address) bool { return p.Hex() == args.Current.Id() }) &&
		t.TotalSellTaxBasisPoints.Cmp(constants.BigZero) > 0 &&
		t.SellTaxBasisPoints.Cmp(constants.BigZero) > 0 {
		tax := new(big.Int).Mul(input, t.SellTaxBasisPoints)
		return tax.Sub(input, tax.Div(tax, virtualAgentTokenTaxDenorminator))
	}
	return input
}

func (t *virtualAgentToken) Output(output *big.Int, args TaxTokenArgs) *big.Int {
	if slices.Some(t.LiquidityPools, func(_ int, p common.Address) bool { return p.Hex() == args.Current.Id() }) &&
		t.TotalBuyTaxBasisPoints.Cmp(constants.BigZero) > 0 &&
		t.BuyTaxBasisPoints.Cmp(constants.BigZero) > 0 {
		tax := new(big.Int).Mul(output, t.BuyTaxBasisPoints)
		return tax.Sub(output, tax.Div(tax, virtualAgentTokenTaxDenorminator))
	}
	return output
}

func virtualAgentTokenHook(t token.Token) token.Token {
	if strings.Index(t.Name(), "by Virtuals") < 0 {
		// naive check by token name
		return t
	}

	chainId := t.ChainId()
	address := t.Address().Hex()
	key := fmt.Sprintf("virtual:%d:agent:tokens", chainId)
	if data, err := rdb.GetFromHash(key, address); err == nil && data != "" {
		if data == address {
			// cache for non agent tokens with "by Virtuals" names
			return t
		}
		var vt virtualAgentToken
		if err = json.Unmarshal([]byte(data), &vt); err == nil {
			vt.Token = t
			return &vt
		}
	}

	m := multicall.MulticallOfChain(chainId)
	mc := multicall.NewContract(t.Address(), abis.Get(erc20.VirtualAgentTokenABI))
	calls := []*multicall.ContractCall{
		mc.Call("liquidityPools"),
		mc.Call("totalBuyTaxBasisPoints"),
		mc.Call("projectBuyTaxBasisPoints"),
		mc.Call("totalSellTaxBasisPoints"),
		mc.Call("projectSellTaxBasisPoints"),
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	results, err := m.TryAggregate(ctx, calls...)
	if err != nil {
		l := chainId.Logger().With().Str("scope", "virtualAgentTokenHook").Logger()
		l.Error().Str("address", address).Err(err).Msg("failed trying to fetch virtual agent token info")
		return t
	}
	if slices.Some(results, func(_ int, r multicall.Result) bool { return !r.Success }) {
		// not a valid virtual agent token
		rdb.AddToHash(key, address, address)
		return t
	}

	vt := &virtualAgentToken{
		Token:                   t,
		LiquidityPools:          results[0].Data().([]common.Address),
		TotalBuyTaxBasisPoints:  results[1].Data().(*big.Int),
		BuyTaxBasisPoints:       new(big.Int).SetUint64(uint64(results[2].Data().(uint16))),
		TotalSellTaxBasisPoints: results[3].Data().(*big.Int),
		SellTaxBasisPoints:      new(big.Int).SetUint64(uint64(results[4].Data().(uint16))),
	}
	if data, err := json.Marshal(vt); err == nil {
		rdb.AddToHash(key, address, data)
	}
	return vt
}
