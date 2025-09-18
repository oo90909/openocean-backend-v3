package staking

import (
	"context"
	"math/big"
	"strconv"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
	"github.com/shurcooL/graphql"
)

var mapleRouterAbi, _ = abi.JSON(strings.NewReader(`[
{
        "inputs": [
            {
                "internalType": "uint256",
                "name": "bitmap_",
                "type": "uint256"
            },
            {
                "internalType": "uint256",
                "name": "deadline_",
                "type": "uint256"
            },
            {
                "internalType": "uint8",
                "name": "auth_v",
                "type": "uint8"
            },
            {
                "internalType": "bytes32",
                "name": "auth_r",
                "type": "bytes32"
            },
            {
                "internalType": "bytes32",
                "name": "auth_s",
                "type": "bytes32"
            },
            {
                "internalType": "uint256",
                "name": "amount_",
                "type": "uint256"
            },
            {
                "internalType": "bytes32",
                "name": "depositData_",
                "type": "bytes32"
            }
        ],
        "name": "authorizeAndDeposit",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "shares_",
                "type": "uint256"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    },
	{
        "inputs": [
            {
                "internalType": "uint256",
                "name": "amount_",
                "type": "uint256"
            },
            {
                "internalType": "bytes32",
                "name": "depositData_",
                "type": "bytes32"
            }
        ],
        "name": "deposit",
        "outputs": [
            {
                "internalType": "uint256",
                "name": "shares_",
                "type": "uint256"
            }
        ],
        "stateMutability": "nonpayable",
        "type": "function"
    }
]`))

var permissionAbi, _ = abi.JSON(strings.NewReader(`[
    {
        "inputs": [
            {
                "internalType": "address",
                "name": "poolManager_",
                "type": "address"
            },
            {
                "internalType": "address[]",
                "name": "lenders_",
                "type": "address[]"
            },
            {
                "internalType": "bytes32",
                "name": "functionId_",
                "type": "bytes32"
            }
        ],
        "name": "hasPermission",
        "outputs": [
            {
                "internalType": "bool",
                "name": "hasPermission_",
                "type": "bool"
            }
        ],
        "stateMutability": "view",
        "type": "function"
    }
]`))

var functionId = [32]byte{'P', ':', 'd', 'e', 'p', 'o', 's', 'i', 't'}

type MapleProtocolFactory struct {
	protocol.BaseFactory

	client  *graphql.Client
	asset   token.Token
	wrapper token.Token
	p       protocol.Protocol
}

func NewMapleProtocolFactory(ctx protocol.Context, name name.ProtocolName, address, manager, permission common.Address, asset, wrapper token.Token, graphUrl string) protocol.Factory {
	f := &MapleProtocolFactory{
		client:  graphql.NewClient(graphUrl, nil),
		asset:   asset,
		wrapper: wrapper,
	}
	f.EnsureBaseFactory(ctx, address, name)

	p := &mapleProtocol{router: address, manager: manager, permission: permission, asset: asset, wrapper: wrapper}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{wrapper.Address()}, nil) // no subscription is required
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(10 * time.Second)
	p.EnsureBaseProtocol(f, wrapper.Address())
	p.Abi = abis.Get(staking.WoethABI)
	f.p = p
	return f
}

func (f *MapleProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if f.asset.Equals(from) && f.wrapper.Equals(to) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

type mapleState struct {
	TotalSupply *big.Int `json:"ts"`
	TotalAssets *big.Int `json:"ta"`
	Permission  bool     `json:"p"`
}

type mapleProtocol struct {
	protocol.BaseStatefulProtocol[mapleState]

	router     common.Address
	manager    common.Address
	permission common.Address
	asset      token.Token
	wrapper    token.Token
}

func (p *mapleProtocol) Supports(t token.Token) bool {
	return p.asset.Equals(t) || p.wrapper.Equals(t)
}

func (p *mapleProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &mapleState{
		TotalSupply: raws[0].(*big.Int),
		TotalAssets: raws[1].(*big.Int),
		Permission:  raws[2].(bool),
	}
}

func (p *mapleProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	pc := multicall.NewContract(p.permission, &permissionAbi)
	conf, _ := config.Chain(p.ChainId().Name())
	caller := common.HexToAddress(conf.CallerContract)
	return []*multicall.ContractCall{
		mc.Call("totalSupply"),
		mc.Call("totalAssets"),
		pc.Call("hasPermission", p.manager, []common.Address{caller}, functionId),
	}
}

func (p *mapleProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(275_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if from.Equals(p.wrapper) {
			return constants.BigZero, gas, nil
		}

		asset_ := uint256.MustFromBig(input)
		totalSupply_ := uint256.MustFromBig(state.TotalSupply)
		totalAssets_ := uint256.MustFromBig(state.TotalAssets)

		shares := new(uint256.Int)
		if totalSupply_.IsZero() {
			shares.Set(asset_)
		} else {
			shares = shares.Mul(asset_, totalSupply_).Div(shares, totalAssets_)
		}
		return shares.ToBig(), gas, nil
	}
}

func (p *mapleProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	state := p.StaleState()

	var bias *big.Int
	var data []byte
	if state.Permission {
		bias = big.NewInt(4)
		data, _ = mapleRouterAbi.Pack("deposit", amount, constants.ZeroAddress.Hash())
	} else {
		q, err := p.Factory().(*MapleProtocolFactory).getSignature(b.Request.Caller.Hex(), p.wrapper.Hex())
		if err != nil {
			panic(err)
		}
		sign := q.GetPoolSignature
		bias = big.NewInt(4 + 5*32)
		bitmap_ := big.NewInt(int64(sign.Bitmap))
		deadline_ := big.NewInt(int64(sign.Deadline))
		auth_r := common.HexToHash(string(sign.R))
		auth_s := common.HexToHash(string(sign.S))
		auth_v := convertV(sign.V)
		data, _ = mapleRouterAbi.Pack("authorizeAndDeposit", bitmap_, deadline_, auth_v, auth_r, auth_s, amount, constants.ZeroAddress.Hash())
	}

	call := b.BuildCallWithTarget(data, p.router)
	approve, approveBias := b.SafeApproveCall(from, p.router, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

type Query struct {
	GetPoolSignature struct {
		Deadline graphql.Int
		Bitmap   graphql.Int
		R        graphql.String
		S        graphql.String
		V        graphql.String
	} `graphql:"getPoolSignature(lender: $lender, poolId: $poolId)"`
}

func (f *MapleProtocolFactory) getSignature(lender, poolId string) (*Query, error) {
	var q Query
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := f.client.Query(ctx, &q, map[string]any{"lender": graphql.String(lender), "poolId": graphql.String(poolId)})
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func convertV(v graphql.String) uint8 {
	rawV, _ := strconv.Atoi(string(v))

	switch rawV {
	case 0:
		return 27
	case 1:
		return 28
	}
	return uint8(rawV)
}
