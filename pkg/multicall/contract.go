package multicall

import (
	"fmt"

	"backend.v3/abis/generated/multicall2"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

type Contract struct {
	address common.Address
	abi     *abi.ABI
}

func NewContract(address common.Address, abi *abi.ABI) *Contract {
	return &Contract{address: address, abi: abi}
}

func (c *Contract) Call(name string, args ...any) *ContractCall {
	if method, ok := c.abi.Methods[name]; ok {
		return &ContractCall{address: c.address, method: method, args: args}
	}
	return nil
}

type ContractCall struct {
	address common.Address
	method  abi.Method
	args    []any
}

func (cc *ContractCall) Method() abi.Method {
	return cc.method
}

func (cc *ContractCall) Args() []any {
	return cc.args
}

func (cc *ContractCall) mutlicall() multicall2.Multicall2Call {
	if calldata, err := cc.method.Inputs.Pack(cc.args...); err != nil {
		panic(err)
	} else {
		return multicall2.Multicall2Call{Target: cc.address, CallData: append(cc.method.ID, calldata...)}
	}
}

func (cc *ContractCall) String() string {
	return fmt.Sprintf("call %s of contract %s with %v", cc.method.RawName, cc.address, cc.args)
}
