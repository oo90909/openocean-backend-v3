package staking

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/staking"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type PolProtocolFactory struct {
	protocol.BaseFactory

	matic token.Token
	pol   token.Token
	p     protocol.Protocol
}

func NewPolProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address, matic, pol token.Token) protocol.Factory {
	f := &PolProtocolFactory{matic: matic, pol: pol}
	f.EnsureBaseFactory(ctx, address, name)
	f.Flgs.Wrapping = true

	p := &PolProtocol{matic: matic, pol: pol}
	p.EnsureStatefulLogSubscriber(ctx, []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(staking.PolABI)
	p.LogSubscriberConfig.PollingBlocks = ctx.ChainId().BlocksInDuration(time.Minute)
	f.p = p

	return f
}

func (f *PolProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.matic.Equals(to) && f.pol.Equals(from)) || (f.matic.Equals(from) && f.pol.Equals(to)) {
		return []protocol.Protocol{f.p}
	}
	return nil
}

func (f *PolProtocolFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.pol.Equals(wrapper) {
		return f.matic
	}
	return nil
}

type polState struct {
	Unlocked      bool     `json:"ul"`
	MacticBalance *big.Int `json:"mb"`
	PolBalance    *big.Int `json:"pb"`
}

type PolProtocol struct {
	protocol.BaseStatefulProtocol[polState]

	matic token.Token
	pol   token.Token
}

func (p *PolProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &polState{
		Unlocked:      raws[0].(bool),
		MacticBalance: raws[1].(*big.Int),
		PolBalance:    raws[2].(*big.Int),
	}
}

func (p *PolProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("unmigrationLocked"),
		multicall.NewContract(p.matic.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.pol.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *PolProtocol) Supports(t token.Token) bool {
	return p.matic.Equals(t) || p.pol.Equals(t)
}

func (p *PolProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(90_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := input
		if p.matic.Equals(to) {
			if state.Unlocked || output.Cmp(state.PolBalance) > 0 {
				output = constants.BigZero
			}
		} else {
			if output.Cmp(state.MacticBalance) > 0 {
				output = constants.BigZero
			}
		}
		return output, gas, nil
	}
}

func (p *PolProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var method string
	if p.matic.Equals(from) {
		method = "migrate"

	} else {
		method = "unmigrate"
	}
	data, _ := p.Abi.Pack(method, amount)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *PolProtocol) processLog(s *polState, log *types.Log, header *types.Header) (*polState, error) {
	if log.Topics[0] == p.Abi.Events["UnmigrationLockUpdated"].ID {
		sync := new(staking.PolUnmigrationLockUpdated)
		if err := state.Unpack(sync, "UnmigrationLockUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &polState{
			Unlocked:      sync.Lock,
			MacticBalance: s.MacticBalance,
			PolBalance:    s.PolBalance,
		}, nil
	}
	return nil, nil
}
