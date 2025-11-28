package balancer

import (
	"math/big"
	goslices "slices"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/slices"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/shurcooL/graphql"
)

type PoolType string

type GqlPoolType string

// PoolTypes
const (
	PoolTypeStable           PoolType = "Stable"
	PoolTypeMetaStable       PoolType = "MetaStable"
	PoolTypeWeighted         PoolType = "Weighted"
	PoolTypeComposableStable PoolType = "ComposableStable"
	PoolTypeStableSurge      PoolType = "StableSurge"

	PoolTypeGyro2 PoolType = "Gyro2"
	PoolTypeGyro3 PoolType = "Gyro3"
	PoolTypeGyroE PoolType = "GyroE"

	PoolTypeReClamm PoolType = "ReClamm"

	PoolStable           GqlPoolType = "STABLE"
	PoolComposableStable GqlPoolType = "COMPOSABLE_STABLE"
)

var maxLimit = new(big.Int).Sub(new(big.Int).Lsh(constants.BigOne, 255), constants.BigOne)

type V2GraphPool struct {
	Id       graphql.String
	Address  graphql.String
	PoolType graphql.String
	Tokens   []struct {
		Address  graphql.String
		Decimals graphql.Int
		Symbol   graphql.String
		Name     graphql.String
	}
	TokensList []graphql.String
}

type V2BeraGraphPool struct {
	Id        graphql.String
	Address   graphql.String
	Type      graphql.String
	AllTokens []struct {
		Address  graphql.String
		Decimals graphql.Int
		Symbol   graphql.String
		Name     graphql.String
	}
}

type V2Pool struct {
	*V2GraphPool

	tokens  []token.Token
	pools   []*V2Pool
	ensured bool
	pr      protocol.Protocol
}

func (p *V2Pool) ensure(chainId chain.ChainId, pools map[string]*V2Pool) *V2Pool {
	if !p.ensured {
		tokens := make([]token.Token, len(p.Tokens))
		for i := range p.Tokens {
			tokens[i] = token.NewPartialToken(chainId, common.HexToAddress(string(p.Tokens[i].Address)), uint8(p.Tokens[i].Decimals))
		}
		// sort tokens according to p.TokensList
		goslices.SortStableFunc(tokens, func(a, b token.Token) int {
			i := goslices.IndexFunc(p.TokensList, func(s graphql.String) bool { return strings.ToLower(a.Hex()) == string(s) })
			j := goslices.IndexFunc(p.TokensList, func(s graphql.String) bool { return strings.ToLower(b.Hex()) == string(s) })
			return i - j
		})
		p.tokens = tokens

		p.pools = make([]*V2Pool, len(tokens))
		for i, t := range p.TokensList {
			if t != p.Address {
				if pool, ok := pools[string(t)]; ok {
					p.pools[i] = pool.ensure(chainId, pools)
				}
			}
		}

		p.ensured = true
	}
	return p
}

func (p *V2Pool) addProtocolTo(f *BalancerV2ProtocolFactory, protocols map[string][]protocol.Protocol) protocol.Protocol {
	if p.pr == nil {
		p.pr = p.createProtocol(f, protocols)
		if p.pr != nil {
			tokens := make([]token.Token, 0)
			for i, t := range p.tokens {
				if p.TokensList[i] != p.Address && p.pools[i] == nil {
					tokens = append(tokens, t)
				}
			}
			backendTokens := make([]token.Token, 0)
			for _, b := range p.pools {
				if b != nil {
					backendTokens = b.backendTokens(backendTokens)
				}
			}

			for i := 0; i < len(tokens); i++ {
				for j := i + 1; j < len(tokens); j++ {
					token0 := tokens[i]
					token1 := tokens[j]
					if token1.SortsBefore(token0) {
						token0, token1 = token1, token0
					}
					pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
					ps, ok := protocols[pair]
					if !ok {
						ps = make([]protocol.Protocol, 0, 1)
					}
					protocols[pair] = append(ps, p.pr)
				}
				for j := 0; j < len(backendTokens); j++ {
					token0 := tokens[i]
					token1 := backendTokens[j]
					if token1.SortsBefore(token0) {
						token0, token1 = token1, token0
					}
					pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
					ps, ok := protocols[pair]
					if !ok {
						ps = make([]protocol.Protocol, 0, 1)
					}
					protocols[pair] = append(ps, p.pr)
				}
			}
		}
	}
	return p.pr
}

func (p *V2Pool) backendTokens(tokens []token.Token) []token.Token {
	for i, t := range p.tokens {
		if p.TokensList[i] != p.Address && p.pools[i] == nil {
			tokens = append(tokens, t)
		}
	}
	for _, b := range p.pools {
		if b != nil {
			// TODO recursive composable backends
			tokens = b.backendTokens(tokens)
		}
	}
	return tokens
}

func (p *V2Pool) createProtocol(f *BalancerV2ProtocolFactory, protocols map[string][]protocol.Protocol) protocol.Protocol {
	// ensure backends
	var backends []protocol.Protocol
	for _, pool := range p.pools {
		if pool != nil {
			if pr := pool.addProtocolTo(f, protocols); pr != nil {
				backends = append(backends, pr)
			}
		}
	}
	address := common.HexToAddress(string(p.Address))

	// if strings.HasSuffix(string(p.PoolType), "Linear") {
	// 	pr := &balancerV2LinearProtocol{
	// 		baseBalanceV2Protocol: baseBalanceV2Protocol{
	// 			vault:    f.Address,
	// 			poolId:   common.HexToHash(string(p.Id)),
	// 			poolType: string(p.PoolType),
	// 			tokens:   p.tokens,
	// 			backends: backends,
	// 		},
	// 	}
	// 	pr.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil) // TODO
	// 	pr.EnsureBaseProtocol(f, address)
	// 	pr.Flgs.Sendable = true
	// 	pr.Abi = abis.Get(balancer.BalancerV2LinearPoolABI)
	//  pr.LogSubscriberConfig.Collaterals = []common.Address{f.Address}
	// 	return pr
	// }

	switch PoolType(p.PoolType) {
	case PoolTypeStable, PoolTypeMetaStable:
		pr := &balancerV2StableProtocol{
			baseBalanceV2Protocol: baseBalanceV2Protocol{
				vault:    f.Address,
				poolId:   common.HexToHash(string(p.Id)),
				poolType: PoolType(p.PoolType),
				tokens:   p.tokens,
				backends: backends,
			},
		}
		pr.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, pr.processLog)
		pr.EnsureBaseProtocol(f, address)
		pr.Flgs.Sendable = true
		pr.Abi = abis.Get(balancer.BalancerV2MetaStablePoolABI)
		pr.LogSubscriberConfig.Collaterals = []common.Address{f.Address}
		pr.LogSubscriberConfig.PollingBlocks = pr.ChainId().BlocksInDuration(10 * time.Second)
		return pr

	case PoolTypeWeighted:
		pr := &balancerV2WeightedProtocol{
			baseBalanceV2Protocol: baseBalanceV2Protocol{
				vault:    f.Address,
				poolId:   common.HexToHash(string(p.Id)),
				poolType: PoolType(p.PoolType),
				tokens:   p.tokens,
				backends: backends,
			},
		}
		pr.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, pr.processLog)
		pr.EnsureBaseProtocol(f, address)
		pr.Flgs.Sendable = true
		pr.Abi = abis.Get(balancer.BalancerV2WeightedPoolABI)
		pr.LogSubscriberConfig.Collaterals = []common.Address{f.Address}
		pr.LogSubscriberConfig.PollingBlocks = pr.ChainId().BlocksInDuration(10 * time.Second)
		return pr

	case PoolTypeComposableStable:
		pr := &balancerV2ComposableStableProtocol{
			baseBalanceV2Protocol: baseBalanceV2Protocol{
				vault:    f.Address,
				poolId:   common.HexToHash(string(p.Id)),
				poolType: PoolType(p.PoolType),
				tokens:   p.tokens,
				backends: backends,
			},
		}
		pr.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, pr.processLog)
		pr.EnsureBaseProtocol(f, address)
		pr.Flgs.Sendable = true
		pr.Abi = abis.Get(balancer.BalancerV2ComposableStablePoolABI)
		pr.LogSubscriberConfig.Collaterals = []common.Address{f.Address}
		pr.LogSubscriberConfig.PollingBlocks = pr.ChainId().BlocksInDuration(10 * time.Second)
		return pr

	case PoolTypeGyro2:
		pr := &gyro2Protocol{
			baseBalanceV2Protocol: baseBalanceV2Protocol{
				vault:    f.Address,
				poolId:   common.HexToHash(string(p.Id)),
				poolType: PoolType(p.PoolType),
				tokens:   p.tokens,
				backends: backends,
			},
		}
		pr.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, pr.processLog)
		pr.EnsureBaseProtocol(f, address)
		pr.Flgs.Sendable = true
		pr.Abi = abis.Get(balancer.BalancerV2Gyro2PoolABI)
		pr.LogSubscriberConfig.Collaterals = []common.Address{f.Address}
		pr.LogSubscriberConfig.PollingBlocks = pr.ChainId().BlocksInDuration(10 * time.Second)
		return pr

	case PoolTypeGyro3:
		pr := &gyro3Protocol{
			baseBalanceV2Protocol: baseBalanceV2Protocol{
				vault:    f.Address,
				poolId:   common.HexToHash(string(p.Id)),
				poolType: PoolType(p.PoolType),
				tokens:   p.tokens,
				backends: backends,
			},
		}
		pr.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, pr.processLog)
		pr.EnsureBaseProtocol(f, address)
		pr.Flgs.Sendable = true
		pr.Abi = abis.Get(balancer.BalancerV2Gyro3PoolABI)
		pr.LogSubscriberConfig.Collaterals = []common.Address{f.Address}
		pr.LogSubscriberConfig.PollingBlocks = pr.ChainId().BlocksInDuration(10 * time.Second)
		return pr

	case PoolTypeGyroE:
		pr := &gyroEProtocol{
			baseBalanceV2Protocol: baseBalanceV2Protocol{
				vault:    f.Address,
				poolId:   common.HexToHash(string(p.Id)),
				poolType: PoolType(p.PoolType),
				tokens:   p.tokens,
				backends: backends,
			},
		}
		pr.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, pr.processLog)
		pr.EnsureBaseProtocol(f, address)
		pr.Flgs.Sendable = true
		pr.Abi = abis.Get(balancer.BalancerV2GyroEPoolABI)
		pr.LogSubscriberConfig.Collaterals = []common.Address{f.Address}
		pr.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
		return pr
	}

	return nil
}

type composableBalancerV2Protocol interface {
	protocol.Protocol
	PoolId() [32]byte
	Tokens() []token.Token
	computeJoin(t token.Token, blockNumber uint64, compute distribution.Compute) distribution.Compute
	computeExit(t token.Token, blockNumber uint64, compute distribution.Compute) distribution.Compute
}

type baseBalanceV2Protocol struct {
	vault    common.Address
	poolId   common.Hash
	poolType PoolType
	tokens   []token.Token
	backends []protocol.Protocol
}

func (p *baseBalanceV2Protocol) PoolId() [32]byte {
	return p.poolId
}

func (p *baseBalanceV2Protocol) Tokens() []token.Token {
	return p.tokens
}

func (p *baseBalanceV2Protocol) Backends() []protocol.Protocol {
	return p.backends
}

func (p *baseBalanceV2Protocol) Supports(t token.Token) bool {
	if goslices.ContainsFunc(p.tokens, func(v token.Token) bool {
		return v.Equals(t)
	}) {
		return true
	}
	return slices.Some(p.backends, func(i int, p protocol.Protocol) bool {
		return p.Supports(t)
	})
}

func (p *baseBalanceV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := b.Request.Caller
	singleRoute, _ := b.SingleAndDirectRoute()
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}

	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var call openocean.IOpenOceanCallerCallDescription
	var bias *big.Int
	i := goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	if i >= 0 && j >= 0 {
		swap, _ := v2VaultAbi.Pack(
			"swap",
			balancer.IVaultSingleSwap{
				PoolId:   p.poolId,
				AssetIn:  from.Address(),
				AssetOut: to.Address(),
				Amount:   amount,
				UserData: []byte{},
			},
			balancer.IVaultFundManagement{
				Sender:    b.Request.Caller,
				Recipient: receiver,
			},
			constants.BigZero,
			constants.Deadline,
		)
		call = b.BuildCallWithTarget(swap, p.vault)
		bias = big.NewInt(4 + 32*11)
	} else if c, ok := p.composableBackend(); ok {
		assets := []common.Address{from.Address(), c.Address(), to.Address()}
		limits := []*big.Int{maxLimit} // TODO limits
		input := amount
		var steps []balancer.IVaultBatchSwapStep
		for idx := 0; idx < len(assets)-1; idx++ {
			poolId := p.poolId
			if (idx == 0 && i < 0) || (idx == 1 && j < 0) {
				poolId = c.PoolId()
			}
			if idx != 0 {
				input = constants.BigZero
			}
			steps = append(steps, balancer.IVaultBatchSwapStep{
				PoolId:        poolId,
				AssetInIndex:  big.NewInt(int64(idx)),
				AssetOutIndex: big.NewInt(int64(idx + 1)),
				Amount:        input,
				UserData:      []byte{},
			})
			limits = append(limits, constants.BigZero)
		}

		swap, _ := v2VaultAbi.Pack(
			"batchSwap",
			uint8(0),
			steps,
			assets,
			balancer.IVaultFundManagement{
				Sender:    b.Request.Caller,
				Recipient: receiver,
			},
			limits,
			constants.Deadline,
		)
		call = b.BuildCallWithTarget(swap, p.vault)
		bias = big.NewInt(4 + 32*15)
	}

	approve, approveBias := b.SafeApproveCall(from, p.vault, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *baseBalanceV2Protocol) processBalances(balances []*big.Int, log *types.Log) error {
	switch log.Topics[0] {
	case v2VaultAbi.Events["Swap"].ID:
		event := new(balancer.BalancerV2VaultSwap)
		if err := state.Unpack(event, "Swap", v2VaultAbi, log); err != nil {
			return err
		}
		in := goslices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.TokenIn })
		out := goslices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == event.TokenOut })
		if in < 0 || out < 0 {
			return state.ErrInvalidLogReceived
		}
		balances[in] = new(big.Int).Add(balances[in], event.AmountIn)
		balances[out] = new(big.Int).Sub(balances[out], event.AmountOut)

	case v2VaultAbi.Events["PoolBalanceChanged"].ID:
		event := new(balancer.BalancerV2VaultPoolBalanceChanged)
		if err := state.Unpack(event, "PoolBalanceChanged", v2VaultAbi, log); err != nil {
			return err
		}
		for i, t := range event.Tokens {
			if idx := goslices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Address() == t }); idx >= 0 {
				balances[idx] = new(big.Int).Add(balances[idx], new(big.Int).Sub(event.Deltas[i], event.ProtocolFeeAmounts[i]))
			}
		}
	}

	return nil
}

func (p *baseBalanceV2Protocol) composableBackend() (composableBalancerV2Protocol, bool) {
	if len(p.backends) > 0 {
		p, ok := p.backends[0].(composableBalancerV2Protocol)
		return p, ok
	}
	return nil, false
}
