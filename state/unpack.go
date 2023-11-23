package state

import (
	"backend.v3/abis"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func Unpack(out interface{}, event string, a *abi.ABI, log *types.Log) error {
	if len(log.Data) > 0 {
		if err := a.UnpackIntoInterface(out, event, log.Data); err != nil {
			return err
		}
	}
	var indexed abi.Arguments
	for _, arg := range a.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	return abi.ParseTopics(out, indexed, log.Topics[1:])
}

func UnpackTokenTransfer(log *types.Log) (ok bool, from common.Address, to common.Address) {
	if log.Topics[0] == abis.Erc20Abi.Events["Transfer"].ID {
		ok = true
		from = common.BytesToAddress(log.Topics[1][:])
		to = common.BytesToAddress(log.Topics[2][:])
	}
	return
}
