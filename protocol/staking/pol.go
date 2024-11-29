package staking

import (
	"math/big"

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

type PolMigratorFactory struct {
	protocol.BaseFactory

	matic token.Token
	pol   token.Token
	m     *polMigrator
}

func NewPolMigratorFactory(ctx protocol.Context, name name.ProtocolName, migrator common.Address, matic, pol token.Token) protocol.Factory {
	f := &PolMigratorFactory{matic: matic, pol: pol}
	f.EnsureBaseFactory(ctx, migrator, name)
	f.Flgs.Wrapping = true

	m := &polMigrator{matic: matic, pol: pol}
	m.EnsureStatefulLogSubscriber(ctx, []common.Address{migrator}, m.processLog)
	m.EnsureBaseProtocol(f, migrator)
	m.Flgs.Slipless = true
	m.Abi = abis.Get(staking.PolMigratorABI)
	f.m = m

	return f
}

func (f *PolMigratorFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if (f.matic.Equals(to) && f.pol.Equals(from)) || (f.matic.Equals(from) && f.pol.Equals(to)) {
		return []protocol.Protocol{f.m}
	}
	return nil
}

func (f *PolMigratorFactory) UnderlyingOf(wrapper token.Token) token.Token {
	if f.matic.Equals(wrapper) {
		return f.pol
	}
	return nil
}

type polState struct {
	UnmigrationLocked bool     `json:"ul"`
	MacticBalance     *big.Int `json:"mb"`
	PolBalance        *big.Int `json:"pb"`
}

type polMigrator struct {
	protocol.BaseStatefulProtocol[polState]

	matic token.Token
	pol   token.Token
}

func (p *polMigrator) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &polState{
		UnmigrationLocked: raws[0].(bool),
		MacticBalance:     raws[1].(*big.Int),
		PolBalance:        raws[2].(*big.Int),
	}
}

func (p *polMigrator) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("unmigrationLocked"),
		multicall.NewContract(p.matic.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.pol.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
	}
}

func (p *polMigrator) Supports(t token.Token) bool {
	return p.matic.Equals(t) || p.pol.Equals(t)
}

func (p *polMigrator) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(90_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)
		if p.matic.Equals(from) {
			if output.Cmp(state.PolBalance) > 0 {
				output = constants.BigZero
			}
		} else if state.UnmigrationLocked || output.Cmp(state.MacticBalance) > 0 {
			output = constants.BigZero
		}
		return output, gas, nil
	}
}

func (p *polMigrator) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var data []byte
	if p.matic.Equals(from) {
		data, _ = p.Abi.Pack("migrate", amount)
	} else {
		data, _ = p.Abi.Pack("unmigrate", amount)
	}
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *polMigrator) processLog(s *polState, log *types.Log, header *types.Header) (*polState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["UnmigrationLockUpdated"].ID:
		event := new(staking.PolMigratorUnmigrationLockUpdated)
		if err := state.Unpack(event, "UnmigrationLockUpdated", p.Abi, log); err != nil {
			return nil, err
		}
		return &polState{
			UnmigrationLocked: event.Lock,
			MacticBalance:     s.MacticBalance,
			PolBalance:        s.PolBalance,
		}, nil
	case p.Abi.Events["Migrated"].ID:
		event := new(staking.PolMigratorMigrated)
		if err := state.Unpack(event, "Migrated", p.Abi, log); err != nil {
			return nil, err
		}
		return &polState{
			UnmigrationLocked: s.UnmigrationLocked,
			MacticBalance:     new(big.Int).Add(s.MacticBalance, event.Amount),
			PolBalance:        new(big.Int).Sub(s.PolBalance, event.Amount),
		}, nil
	case p.Abi.Events["Unmigrated"].ID:
		event := new(staking.PolMigratorUnmigrated)
		if err := state.Unpack(event, "Unmigrated", p.Abi, log); err != nil {
			return nil, err
		}
		return &polState{
			UnmigrationLocked: s.UnmigrationLocked,
			MacticBalance:     new(big.Int).Sub(s.MacticBalance, event.Amount),
			PolBalance:        new(big.Int).Add(s.PolBalance, event.Amount),
		}, nil
	default:
		return nil, nil
	}
}
