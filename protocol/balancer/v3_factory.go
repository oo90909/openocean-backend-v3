package balancer

import (
	"slices"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/balancer"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	v3FactoryAbi = abis.Get(balancer.BalancerV3FactoryABI)
	v3VaultAbi   = abis.Get(balancer.BalancerV3VaultABI)
	v3RouterAbi  = abis.Get(balancer.BalancerV3BatchRouterABI)
)

type BalancerV3ProtocolFactory struct {
	protocol.BaseStatefulProtocolFactory[protocol.NilState]

	vault     common.Address
	router    common.Address
	hook      common.Address
	poolType  PoolType
	pools     set.Set[common.Address]
	disabled  set.Set[common.Address]
	protocols *cache.LoadableSimpleCache[string, []protocol.Protocol]
}

func NewBalancerV3ProtocolFactory(ctx protocol.Context, name name.ProtocolName, poolType PoolType, factory, vault, router common.Address) *BalancerV3ProtocolFactory {
	f := &BalancerV3ProtocolFactory{
		vault:     vault,
		router:    router,
		poolType:  poolType,
		pools:     set.NewSyncMapSet[common.Address](),
		disabled:  set.NewSyncMapSet[common.Address](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = v3FactoryAbi
	return f
}

func NewBalancerV3StableSurgeProtocolFactory(ctx protocol.Context, name name.ProtocolName, factory, vault, router, hook common.Address) *BalancerV3ProtocolFactory {
	f := &BalancerV3ProtocolFactory{
		vault:     vault,
		router:    router,
		hook:      hook,
		poolType:  PoolTypeStableSurge,
		pools:     set.NewSyncMapSet[common.Address](),
		disabled:  set.NewSyncMapSet[common.Address](),
		protocols: cache.NewLoadableSimpleCache[string, []protocol.Protocol](nil), // using GetOrLoad or Reload, Get may panic
	}
	f.EnsureStatefulLogSubscriber(ctx, []common.Address{factory}, f.processLog)
	f.EnsureBaseFactory(ctx, factory, name)
	f.Abi = v3FactoryAbi
	return f
}

func (f *BalancerV3ProtocolFactory) Disable(pools ...common.Address) *BalancerV3ProtocolFactory {
	for _, pool := range pools {
		f.disabled.Add(pool)
	}
	return f
}

func (f *BalancerV3ProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	f.BaseStatefulProtocolFactory.AfterRegistered(reg)
	go f.registerProtocols()
}

func (f *BalancerV3ProtocolFactory) registerProtocols() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.registerProtocols()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				f.registerProtocols()
			}()
		}
	}()

	factory, err := balancer.NewBalancerV3FactoryCaller(f.Address, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	pools, err := factory.GetPools(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}

	updated := make([]common.Address, 0)
	for _, pool := range pools {
		if !f.pools.Has(pool) && !f.disabled.Has(pool) {
			updated = append(updated, pool)
		}
	}

	vault := multicall.NewContract(f.vault, v3VaultAbi)
	var calls []*multicall.ContractCall

	if f.poolType == PoolTypeWeighted || f.poolType == PoolTypeGyroE {
		calls = make([]*multicall.ContractCall, 0, len(updated)*2)
		for _, pool := range updated {
			calls = append(calls, vault.Call("getPoolTokens", pool), vault.Call("getHooksConfig", pool))
		}
	} else {
		calls = make([]*multicall.ContractCall, 0, len(updated))
		for _, pool := range updated {
			calls = append(calls, vault.Call("getPoolTokens", pool))
		}
	}

	raws := multicall.Aggregate(multicall.MulticallOfChain(f.ChainId()), calls...)
	for i, pool := range updated {
		if f.poolType == PoolTypeWeighted || f.poolType == PoolTypeGyroE {
			raw := raws[i*2+1]
			var hooksConfig balancer.HooksConfig
			abi.ConvertType(raw, &hooksConfig)
			if hooksConfig.ShouldCallComputeDynamicSwapFee {
				f.Logger.Warn().Str("poolType", string(f.poolType)).Stringer("pool", pool).Stringer("hook", hooksConfig.HooksContract).Msg("unsupported hooked pool")
				f.disabled.Add(pool)
				continue
			}
			tokens := raws[i*2].([]common.Address)
			if err = f.addProtocol(pool, tokens); err != nil {
				return
			}
		} else {
			tokens := raws[i].([]common.Address)
			if err = f.addProtocol(pool, tokens); err != nil {
				return
			}
		}
	}

	return
}

func (f *BalancerV3ProtocolFactory) addProtocol(pool common.Address, addresses []common.Address) (err error) {
	if !f.pools.Has(pool) {
		tl := token.TokenLocatorOfChain(f.ChainId())
		tokens := make([]token.Token, len(addresses))
		for i, addr := range addresses {
			if tokens[i], err = tl.MustLocate(addr); err != nil {
				return
			}
		}

		vault := multicall.NewContract(f.vault, v3VaultAbi)
		calls := make([]*multicall.ContractCall, len(tokens))
		for i, t := range tokens {
			calls[i] = vault.Call("getERC4626BufferAsset", t.Address())
		}
		m := multicall.MulticallOfChain(f.ChainId())
		ctx, cancel := config.RpcContext()
		defer cancel()
		var raws []any
		_, raws, err = m.Aggregate(ctx, calls...)
		if err != nil {
			return
		}
		assets := make([]token.Token, len(raws))
		for i, raw := range raws {
			asset := raw.(common.Address)
			if f.validAsset(asset, tokens, i) {
				if assets[i], err = tl.MustLocate(asset); err != nil {
					return
				}
			}
		}

		if f.pools.Add(pool) {
			p := f.createProtocol(pool, tokens, assets)

			merged := make([]token.Token, len(tokens))
			copy(merged, tokens)
			for _, asset := range assets {
				if asset != nil && !slices.ContainsFunc(merged, func(e token.Token) bool { return e.Equals(asset) }) {
					merged = append(merged, asset)
				}
			}

			for i := 0; i < len(merged); i++ {
				for j := i + 1; j < len(merged); j++ {
					token0 := merged[i]
					token1 := merged[j]
					if token1.SortsBefore(token0) {
						token0, token1 = token1, token0
					}
					pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
					f.protocols.Reload(pair, func(key string, current []protocol.Protocol) ([]protocol.Protocol, error) {
						if len(current) == 0 {
							return []protocol.Protocol{p}, nil
						}
						return append(current, p), nil
					})
				}
			}
		}
	}
	return
}

func (f *BalancerV3ProtocolFactory) createProtocol(address common.Address, tokens []token.Token, assets []token.Token) protocol.Protocol {
	switch f.poolType {
	case PoolTypeGyroE:
		p := &v3GyroEProtocol{
			baseBalanceV3Protocol: baseBalanceV3Protocol{
				vault:    f.vault,
				router:   f.router,
				poolType: f.poolType,
				tokens:   tokens,
				assets:   assets,
			},
		}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil)
		p.EnsureBaseProtocol(f, address)
		p.Abi = abis.Get(balancer.BalancerV2GyroEPoolABI)
		p.LogSubscriberConfig.Collaterals = []common.Address{f.vault}
		p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
		return p

	case PoolTypeGyro2:
		p := &v3Gyro2Protocol{
			baseBalanceV3Protocol: baseBalanceV3Protocol{
				vault:    f.vault,
				router:   f.router,
				poolType: f.poolType,
				tokens:   tokens,
				assets:   assets,
			},
		}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil)
		p.EnsureBaseProtocol(f, address)
		p.Abi = abis.Get(balancer.BalancerV2Gyro2PoolABI)
		p.LogSubscriberConfig.Collaterals = []common.Address{f.vault}
		p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
		return p

	case PoolTypeStable:
		p := &balancerV3StableProtocol{
			baseBalanceV3Protocol: baseBalanceV3Protocol{
				vault:    f.vault,
				router:   f.router,
				poolType: f.poolType,
				tokens:   tokens,
				assets:   assets,
			},
		}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil)
		p.EnsureBaseProtocol(f, address)
		p.Abi = abis.Get(balancer.BalancerV2MetaStablePoolABI)
		p.LogSubscriberConfig.Collaterals = []common.Address{f.vault}
		p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
		return p

	case PoolTypeStableSurge:
		p := &balancerV3StableSurgeProtocol{
			baseBalanceV3Protocol: baseBalanceV3Protocol{
				vault:    f.vault,
				router:   f.router,
				poolType: f.poolType,
				tokens:   tokens,
				assets:   assets,
			},
		}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil)
		p.EnsureBaseProtocol(f, address)
		p.Abi = abis.Get(balancer.BalancerV2MetaStablePoolABI)
		p.LogSubscriberConfig.Collaterals = []common.Address{f.vault}
		p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
		return p

	case PoolTypeWeighted:
		p := &balancerV3WeightedProtocol{
			baseBalanceV3Protocol: baseBalanceV3Protocol{
				vault:    f.vault,
				router:   f.router,
				poolType: f.poolType,
				tokens:   tokens,
				assets:   assets,
			},
		}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil)
		p.EnsureBaseProtocol(f, address)
		p.Abi = abis.Get(balancer.BalancerV2WeightedPoolABI)
		p.LogSubscriberConfig.Collaterals = []common.Address{f.vault}
		p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
		return p

	case PoolTypeReClamm:
		p := &balancerV3ReClammProtocol{
			baseBalanceV3Protocol: baseBalanceV3Protocol{
				vault:    f.vault,
				router:   f.router,
				poolType: f.poolType,
				tokens:   tokens,
				assets:   assets,
			},
		}
		p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, nil)
		p.EnsureBaseProtocol(f, address)
		p.Abi = abis.Get(balancer.BalancerV3ReClammPoolABI)
		p.LogSubscriberConfig.Collaterals = []common.Address{f.vault}
		p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(10 * time.Second)
		return p
	}
	return nil
}

func (f *BalancerV3ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	if !f.protocols.Has(pair) {
		return nil
	}
	ps, _ := f.protocols.Get(pair)
	return ps
}

func (f *BalancerV3ProtocolFactory) processLog(s *protocol.NilState, log *types.Log, header *types.Header) (*protocol.NilState, error) {
	switch log.Topics[0] {
	case f.Abi.Events["PoolCreated"].ID:
		event := new(balancer.BalancerV3FactoryPoolCreated)
		if err := state.Unpack(event, "PoolCreated", f.Abi, log); err != nil {
			return nil, err
		}
		go f.add(event.Pool)
		return nil, nil
	default:
		return nil, nil
	}
}

func (f *BalancerV3ProtocolFactory) add(pool common.Address) (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Error().Stringer("pool", pool).Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.add(pool)
			}()
		}
	}()

	vault, err := balancer.NewBalancerV3VaultCaller(f.vault, f.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	tokens, err := vault.GetPoolTokens(&bind.CallOpts{Context: ctx}, pool)
	if err != nil {
		return
	}
	err = f.addProtocol(pool, tokens)
	return
}

func (f *BalancerV3ProtocolFactory) validAsset(asset common.Address, tokens []token.Token, i int) bool {
	if f.ChainId() == chain.Eth {
		if asset.Hex() == "0x4c9EDD5852cd905f086C759E8383e09bff1E68B3" {
			// USDe's staked 0x9D39A5DE30e57443BfF2A8307A4256c8797A3497 cannot perform redeem or withdraw by vault
			return false
		}
	} else if f.ChainId() == chain.Base {
		if slices.ContainsFunc(tokens, func(v token.Token) bool { return strings.Contains(v.Name(), "yoVault") }) {
			return false
		}
	} else if f.ChainId() == chain.Avalanche {
		if tokens[i].Hex() == "0xA25EaF2906FA1a3a13EdAc9B9657108Af7B703e3" {
			return false
		}
	}
	if slices.ContainsFunc(tokens, func(v token.Token) bool { return v.Address() == asset }) {
		return false
	}
	return asset != constants.ZeroAddress
}
