package psm

import (
	"fmt"
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/psm"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type LitePsmProtocolFactory struct {
	protocol.BaseFactory

	pocket    common.Address
	protocols map[string][]protocol.Protocol
}

func NewLitePsmProtocolFactory(ctx protocol.Context, name name.ProtocolName, pocket common.Address) *LitePsmProtocolFactory {
	f := &LitePsmProtocolFactory{pocket: pocket, protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, pocket, name)
	return f
}

func (f *LitePsmProtocolFactory) Add(dai, gem token.Token, litePsm common.Address) *LitePsmProtocolFactory {
	p := &LitePsmProtocol{dai: dai, gem: gem, to18ConversionFactor: constants.BigPows[18-gem.Decimals()]}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{litePsm}, p.processLog)
	p.LogSubscriberConfig.Transfers = []token.Token{gem}
	p.EnsureBaseProtocol(f, litePsm)
	p.Flgs.Sendable = true
	p.Abi = abis.Get(psm.PsmABI)

	token0, token1 := dai, gem
	if gem.SortsBefore(dai) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	ps, ok := f.protocols[pair]
	if !ok {
		ps = make([]protocol.Protocol, 0)
	}
	ps = append(ps, p)
	f.protocols[pair] = ps

	return f
}

func (f *LitePsmProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

var (
	toutWhat = hashData([]string{"string"}, []any{"tout"})
	tinWhat  = hashData([]string{"string"}, []any{"tin"})
)

type litePsmState struct {
	Tout       *big.Int `json:"tout"`
	Tin        *big.Int `json:"tin"`
	DaiBalance *big.Int `json:"db"`
	GemBalance *big.Int `json:"ub"`
}

type LitePsmProtocol struct {
	protocol.BaseStatefulProtocol[litePsmState]

	dai                  token.Token
	gem                  token.Token
	to18ConversionFactor *big.Int
}

func (p *LitePsmProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	return &litePsmState{
		Tout:       raws[0].(*big.Int),
		Tin:        raws[1].(*big.Int),
		DaiBalance: raws[2].(*big.Int),
		GemBalance: raws[3].(*big.Int),
	}
}

func (p *LitePsmProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{
		mc.Call("tout"),
		mc.Call("tin"),
		multicall.NewContract(p.dai.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		multicall.NewContract(p.gem.Address(), abis.Erc20Abi).Call("balanceOf", p.Factory().(*LitePsmProtocolFactory).pocket),
	}
}

func (p *LitePsmProtocol) Supports(t token.Token) bool {
	return p.dai.Equals(t) || p.gem.Equals(t)
}

func (p *LitePsmProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := big.NewInt(80_000)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output := new(big.Int).Set(input)

		if state.Tout.Cmp(abi.MaxUint256) == 0 || state.Tin.Cmp(abi.MaxUint256) == 0 {
			output = constants.BigZero

		} else if p.gem.Equals(to) {
			output.Div(output, p.to18ConversionFactor)

			if state.Tout.Cmp(constants.BigZero) > 0 || output.Cmp(state.GemBalance) > 0 {
				output = constants.BigZero
			}
		} else if p.gem.Equals(from) {
			output.Mul(output, p.to18ConversionFactor)

			if output.Cmp(state.DaiBalance) > 0 {
				output = constants.BigZero
			} else if state.Tin.Cmp(constants.BigZero) > 0 {
				fee := new(big.Int).Div(new(big.Int).Mul(output, state.Tin), constants.BigPows[18])
				output.Sub(output, fee)
			}
		}
		return output, gas, nil
	}
}

func (p *LitePsmProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)
	var method string
	var gemAmt *big.Int
	if p.gem.Equals(from) {
		method = "sellGem"
		gemAmt = amount
	} else {
		method = "buyGem"
		gemAmt = new(big.Int).Div(amount, p.to18ConversionFactor)
	}

	data, _ := p.Abi.Pack(method, receiver, gemAmt)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *LitePsmProtocol) processLog(s *litePsmState, log *types.Log, header *types.Header) (*litePsmState, error) {

	if log.Address == p.gem.Address() {
		// token transfer logs
		if ok, from, to := state.UnpackTokenTransfer(log); ok {
			transfer := new(erc20.ERC20Transfer)
			if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
				return nil, err
			}
			bal := s.GemBalance
			if from == p.Factory().(*LitePsmProtocolFactory).pocket {
				bal = new(big.Int).Sub(s.GemBalance, transfer.Value)

			} else if to == p.Factory().(*LitePsmProtocolFactory).pocket {
				bal = new(big.Int).Add(s.GemBalance, transfer.Value)
			}
			return &litePsmState{
				Tout:       s.Tout,
				Tin:        s.Tin,
				DaiBalance: s.DaiBalance,
				GemBalance: bal,
			}, nil
		}
	} else if log.Address == p.dai.Address() {
		if ok, from, to := state.UnpackTokenTransfer(log); ok {
			transfer := new(erc20.ERC20Transfer)
			if err := state.Unpack(transfer, "Transfer", abis.Erc20Abi, log); err != nil {
				return nil, err
			}
			bal := s.DaiBalance
			if from == p.Address() {
				bal = new(big.Int).Sub(s.DaiBalance, transfer.Value)
			} else if to == p.Address() {
				bal = new(big.Int).Add(s.DaiBalance, transfer.Value)
			}
			return &litePsmState{
				Tout:       s.Tout,
				Tin:        s.Tin,
				DaiBalance: bal,
				GemBalance: s.GemBalance,
			}, nil
		}
	} else if log.Topics[0] == p.Abi.Events["File0"].ID {
		event := new(psm.DssLitePsmFile0)
		if err := state.Unpack(event, "File0", p.Abi, log); err != nil {
			return nil, err
		}
		lps := &litePsmState{
			DaiBalance: s.DaiBalance,
			GemBalance: s.GemBalance,
		}
		if toutWhat == event.What {
			lps.Tout = event.Data
			lps.Tin = s.Tin
		} else if tinWhat == event.What {
			lps.Tin = event.Data
			lps.Tout = s.Tout
		}
		return lps, nil
	}
	return nil, nil
}

func hashData(types []string, values []any) common.Hash {
	args := make(abi.Arguments, len(types))
	for i, t := range types {
		typ, _ := abi.NewType(t, "", nil)
		args[i] = abi.Argument{Type: typ}
	}
	bytes, _ := args.Pack(values...)
	hash := crypto.Keccak256Hash(bytes)
	return hash
}
