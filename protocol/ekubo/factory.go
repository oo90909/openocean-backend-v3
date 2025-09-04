package ekubo

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/ekubo"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type ExtensionType int

const (
	ExtensionTypeBase ExtensionType = iota + 1
	ExtensionTypeFullRange
	ExtensionTypeOracle
	ExtensionTypeTwamm
	ExtensionTypeMevResist
	ExtensionTypeNotFound
)

var routerAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "components": [
                    {
                        "internalType": "address",
                        "name": "token0",
                        "type": "address"
                    },
                    {
                        "internalType": "address",
                        "name": "token1",
                        "type": "address"
                    },
                    {
                        "internalType": "Config",
                        "name": "config",
                        "type": "bytes32"
                    }
                ],
                "internalType": "struct PoolKey",
                "name": "poolKey",
                "type": "tuple"
            },
            {
                "internalType": "bool",
                "name": "isToken1",
                "type": "bool"
            },
            {
                "internalType": "int128",
                "name": "amount",
                "type": "int128"
            },
            {
                "internalType": "SqrtRatio",
                "name": "sqrtRatioLimit",
                "type": "uint96"
            },
            {
                "internalType": "uint256",
                "name": "skipAhead",
                "type": "uint256"
            },
            {
                "internalType": "int256",
                "name": "calculatedAmountThreshold",
                "type": "int256"
            },
            {
                "internalType": "address",
                "name": "recipient",
                "type": "address"
            }
        ],
        "name": "swap",
        "outputs": [
            {
                "internalType": "int128",
                "name": "delta0",
                "type": "int128"
            },
            {
                "internalType": "int128",
                "name": "delta1",
                "type": "int128"
            }
        ],
        "stateMutability": "payable",
        "type": "function"
    }
]`))

var dataFetcherAbi = abis.Get(ekubo.EkuboBasicDataFetcherABI)
var twammDataFetcherAbi = abis.Get(ekubo.EkuboTwammDataFetcherABI)

type EkuboProtocolFactory struct {
	protocol.BaseFactory

	router           common.Address
	mevResistRouter  common.Address
	oracle           common.Address
	twamm            common.Address
	mevResist        common.Address
	dataFetcher      common.Address
	twammDataFetcher common.Address
	client           *ekuboClient
	protocols        sync.Map
}

func NewEkuboProtocolFactory(ctx protocol.Context, name name.ProtocolName, address, mevResistRouter, oracle, twamm, mevResist, dataFetcher, twammDataFetcher common.Address, apiUrl string) protocol.Factory {
	f := &EkuboProtocolFactory{
		router:           address,
		mevResistRouter:  mevResistRouter,
		oracle:           oracle,
		twamm:            twamm,
		mevResist:        mevResist,
		dataFetcher:      dataFetcher,
		twammDataFetcher: twammDataFetcher,
	}
	u, _ := url.Parse(apiUrl)
	f.client = &ekuboClient{
		c:      &http.Client{Timeout: 3000 * time.Millisecond},
		apiUrl: u,
	}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *EkuboProtocolFactory) AfterRegistered(reg protocol.FactoryRegistry) {
	ch := make(chan []poolData)
	go f.refreshPoolKeys(ch)
	go f.refreshProtocols(ch)
}

func (f *EkuboProtocolFactory) refreshPoolKeys(ch chan<- []poolData) (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "PoolKyes").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				f.Logger.Warn().Str("refresh", "PoolKyes").Stringer("timeout", f.client.c.Timeout).Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				f.refreshPoolKeys(ch)
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(15 * time.Minute)) // auto refresh after a quarter
				f.refreshPoolKeys(ch)
			}()
		}
	}()

	f.Logger.Info().Msg("refresh ekubo pool keys")
	poolKeys, err := f.client.poolKeys()
	if err != nil {
		return
	}
	ch <- *poolKeys
	return
}

func (f *EkuboProtocolFactory) refreshProtocols(ch <-chan []poolData) {
	defer func() {
		if r := recover(); r != nil {
			f.Logger.WithLevel(zerolog.PanicLevel).Str("refresh", "Protocols").Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			go f.refreshProtocols(ch) // auto restart after paniking  ekuboProtocol
		}
	}()

	tl := token.TokenLocatorOfChain(f.ChainId())
	for poolKeys := range ch {
		if len(poolKeys) == 0 {
			return
		}
		for _, pd := range poolKeys {
			poolId := common.HexToAddress(pd.PoolId)
			if _, ok := f.protocols.Load(poolId); !ok {
				token0, _ := tl.Locate(pd.Token0)
				token1, _ := tl.Locate(pd.Token1)
				if token0 == nil || token1 == nil {
					continue
				}
				extensionType := f.extensionType(&pd)
				if extensionType == ExtensionTypeNotFound {
					continue
				}
				poolKey := &ekubo.PoolKey{
					Token0: pd.Token0,
					Token1: pd.Token1,
					Config: common.HexToHash(pd.Config),
				}
				fee, err := strconv.ParseUint(pd.Fee[2:], 16, 64)
				if err != nil {
					continue
				}

				p := &ekuboProtocol{token0: token0, token1: token1, poolKey: *poolKey, fee: uint64(fee), tickSpacing: pd.TickSpacing, extensionType: extensionType}
				p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{f.router}, nil)
				if extensionType == ExtensionTypeMevResist {
					p.EnsureBaseProtocolWithId(f, f.mevResistRouter, pd.PoolId)
				} else {
					p.EnsureBaseProtocolWithId(f, f.router, pd.PoolId)
				}
				p.LogSubscriberConfig.PollingBlocks = f.ChainId().BlocksInDuration(3 * time.Second)
				p.Abi = &routerAbi
				p.Flgs.Sendable = true
				f.protocols.Store(poolId, p)
			}
		}
	}
}

func (f *EkuboProtocolFactory) GetProtocols(from, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	ps := []protocol.Protocol{}
	f.protocols.Range(func(_, value any) bool {
		p := value.(*ekuboProtocol)
		if p.Supports(from) && p.Supports(to) {
			ps = append(ps, p)
		}
		return true
	})

	return ps
}

func (f *EkuboProtocolFactory) extensionType(pd *poolData) ExtensionType {
	if f.oracle == pd.Extension {
		return ExtensionTypeOracle
	} else if f.mevResist == pd.Extension {
		return ExtensionTypeMevResist
	} else if f.twamm == pd.Extension {
		return ExtensionTypeTwamm
	} else if constants.ZeroAddress == pd.Extension {
		if pd.TickSpacing == 0 {
			return ExtensionTypeFullRange
		}
		return ExtensionTypeBase
	}
	return ExtensionTypeNotFound
}
