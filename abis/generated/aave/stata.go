// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package aave

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// IStaticATokenLMPermitParams is an auto generated low-level Go binding around an user-defined struct.
type IStaticATokenLMPermitParams struct {
	Owner    common.Address
	Spender  common.Address
	Value    *big.Int
	Deadline *big.Int
	V        uint8
	R        [32]byte
	S        [32]byte
}

// IStaticATokenLMSignatureParams is an auto generated low-level Go binding around an user-defined struct.
type IStaticATokenLMSignatureParams struct {
	V uint8
	R [32]byte
	S [32]byte
}

// AaveStataMetaData contains all meta data concerning the AaveStata contract.
var AaveStataMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"staticAToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"underlying\",\"type\":\"address\"}],\"name\":\"StaticTokenCreated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"getStaticATokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIRewardsController\",\"name\":\"rewardsController\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"aToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"staticATokenName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"staticATokenSymbol\",\"type\":\"string\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"}],\"name\":\"RewardTokenRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"INCENTIVES_CONTROLLER\",\"outputs\":[{\"internalType\":\"contractIRewardsController\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"METADEPOSIT_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"METAWITHDRAWAL_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PERMIT_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"POOL\",\"outputs\":[{\"internalType\":\"contractIPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"STATIC__ATOKEN_LM_REVISION\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"aToken\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"asset\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"rewards\",\"type\":\"address[]\"}],\"name\":\"claimRewards\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"onBehalfOf\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"rewards\",\"type\":\"address[]\"}],\"name\":\"claimRewardsOnBehalf\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"rewards\",\"type\":\"address[]\"}],\"name\":\"claimRewardsToSelf\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"collectAndUpdateRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"convertToAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"convertToShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"referralCode\",\"type\":\"uint16\"},{\"internalType\":\"bool\",\"name\":\"depositToAave\",\"type\":\"bool\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getClaimableRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getCurrentRewardsIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getTotalClaimableRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getUnclaimedRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAToken\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"staticATokenName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"staticATokenSymbol\",\"type\":\"string\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"isRegisteredRewardToken\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"maxDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"maxMint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"maxRedeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"maxWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"uint16\",\"name\":\"referralCode\",\"type\":\"uint16\"},{\"internalType\":\"bool\",\"name\":\"depositToAave\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIStaticATokenLM.PermitParams\",\"name\":\"permit\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIStaticATokenLM.SignatureParams\",\"name\":\"sigParams\",\"type\":\"tuple\"}],\"name\":\"metaDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"withdrawFromAave\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIStaticATokenLM.SignatureParams\",\"name\":\"sigParams\",\"type\":\"tuple\"}],\"name\":\"metaWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"previewDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"previewMint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"previewRedeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"previewWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"withdrawFromAave\",\"type\":\"bool\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"refreshRewardTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// AaveStataABI is the input ABI used to generate the binding from.
// Deprecated: Use AaveStataMetaData.ABI instead.
var AaveStataABI = AaveStataMetaData.ABI

// AaveStata is an auto generated Go binding around an Ethereum contract.
type AaveStata struct {
	AaveStataCaller     // Read-only binding to the contract
	AaveStataTransactor // Write-only binding to the contract
	AaveStataFilterer   // Log filterer for contract events
}

// AaveStataCaller is an auto generated read-only Go binding around an Ethereum contract.
type AaveStataCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AaveStataTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AaveStataTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AaveStataFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AaveStataFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AaveStataSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AaveStataSession struct {
	Contract     *AaveStata        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AaveStataCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AaveStataCallerSession struct {
	Contract *AaveStataCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// AaveStataTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AaveStataTransactorSession struct {
	Contract     *AaveStataTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// AaveStataRaw is an auto generated low-level Go binding around an Ethereum contract.
type AaveStataRaw struct {
	Contract *AaveStata // Generic contract binding to access the raw methods on
}

// AaveStataCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AaveStataCallerRaw struct {
	Contract *AaveStataCaller // Generic read-only contract binding to access the raw methods on
}

// AaveStataTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AaveStataTransactorRaw struct {
	Contract *AaveStataTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAaveStata creates a new instance of AaveStata, bound to a specific deployed contract.
func NewAaveStata(address common.Address, backend bind.ContractBackend) (*AaveStata, error) {
	contract, err := bindAaveStata(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AaveStata{AaveStataCaller: AaveStataCaller{contract: contract}, AaveStataTransactor: AaveStataTransactor{contract: contract}, AaveStataFilterer: AaveStataFilterer{contract: contract}}, nil
}

// NewAaveStataCaller creates a new read-only instance of AaveStata, bound to a specific deployed contract.
func NewAaveStataCaller(address common.Address, caller bind.ContractCaller) (*AaveStataCaller, error) {
	contract, err := bindAaveStata(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AaveStataCaller{contract: contract}, nil
}

// NewAaveStataTransactor creates a new write-only instance of AaveStata, bound to a specific deployed contract.
func NewAaveStataTransactor(address common.Address, transactor bind.ContractTransactor) (*AaveStataTransactor, error) {
	contract, err := bindAaveStata(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AaveStataTransactor{contract: contract}, nil
}

// NewAaveStataFilterer creates a new log filterer instance of AaveStata, bound to a specific deployed contract.
func NewAaveStataFilterer(address common.Address, filterer bind.ContractFilterer) (*AaveStataFilterer, error) {
	contract, err := bindAaveStata(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AaveStataFilterer{contract: contract}, nil
}

// bindAaveStata binds a generic wrapper to an already deployed contract.
func bindAaveStata(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AaveStataMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AaveStata *AaveStataRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AaveStata.Contract.AaveStataCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AaveStata *AaveStataRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AaveStata.Contract.AaveStataTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AaveStata *AaveStataRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AaveStata.Contract.AaveStataTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AaveStata *AaveStataCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AaveStata.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AaveStata *AaveStataTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AaveStata.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AaveStata *AaveStataTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AaveStata.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_AaveStata *AaveStataCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_AaveStata *AaveStataSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _AaveStata.Contract.DOMAINSEPARATOR(&_AaveStata.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_AaveStata *AaveStataCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _AaveStata.Contract.DOMAINSEPARATOR(&_AaveStata.CallOpts)
}

// INCENTIVESCONTROLLER is a free data retrieval call binding the contract method 0x10d0ab22.
//
// Solidity: function INCENTIVES_CONTROLLER() view returns(address)
func (_AaveStata *AaveStataCaller) INCENTIVESCONTROLLER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "INCENTIVES_CONTROLLER")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// INCENTIVESCONTROLLER is a free data retrieval call binding the contract method 0x10d0ab22.
//
// Solidity: function INCENTIVES_CONTROLLER() view returns(address)
func (_AaveStata *AaveStataSession) INCENTIVESCONTROLLER() (common.Address, error) {
	return _AaveStata.Contract.INCENTIVESCONTROLLER(&_AaveStata.CallOpts)
}

// INCENTIVESCONTROLLER is a free data retrieval call binding the contract method 0x10d0ab22.
//
// Solidity: function INCENTIVES_CONTROLLER() view returns(address)
func (_AaveStata *AaveStataCallerSession) INCENTIVESCONTROLLER() (common.Address, error) {
	return _AaveStata.Contract.INCENTIVESCONTROLLER(&_AaveStata.CallOpts)
}

// METADEPOSITTYPEHASH is a free data retrieval call binding the contract method 0x63210537.
//
// Solidity: function METADEPOSIT_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataCaller) METADEPOSITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "METADEPOSIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// METADEPOSITTYPEHASH is a free data retrieval call binding the contract method 0x63210537.
//
// Solidity: function METADEPOSIT_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataSession) METADEPOSITTYPEHASH() ([32]byte, error) {
	return _AaveStata.Contract.METADEPOSITTYPEHASH(&_AaveStata.CallOpts)
}

// METADEPOSITTYPEHASH is a free data retrieval call binding the contract method 0x63210537.
//
// Solidity: function METADEPOSIT_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataCallerSession) METADEPOSITTYPEHASH() ([32]byte, error) {
	return _AaveStata.Contract.METADEPOSITTYPEHASH(&_AaveStata.CallOpts)
}

// METAWITHDRAWALTYPEHASH is a free data retrieval call binding the contract method 0x8d948415.
//
// Solidity: function METAWITHDRAWAL_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataCaller) METAWITHDRAWALTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "METAWITHDRAWAL_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// METAWITHDRAWALTYPEHASH is a free data retrieval call binding the contract method 0x8d948415.
//
// Solidity: function METAWITHDRAWAL_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataSession) METAWITHDRAWALTYPEHASH() ([32]byte, error) {
	return _AaveStata.Contract.METAWITHDRAWALTYPEHASH(&_AaveStata.CallOpts)
}

// METAWITHDRAWALTYPEHASH is a free data retrieval call binding the contract method 0x8d948415.
//
// Solidity: function METAWITHDRAWAL_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataCallerSession) METAWITHDRAWALTYPEHASH() ([32]byte, error) {
	return _AaveStata.Contract.METAWITHDRAWALTYPEHASH(&_AaveStata.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataCaller) PERMITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "PERMIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataSession) PERMITTYPEHASH() ([32]byte, error) {
	return _AaveStata.Contract.PERMITTYPEHASH(&_AaveStata.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_AaveStata *AaveStataCallerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _AaveStata.Contract.PERMITTYPEHASH(&_AaveStata.CallOpts)
}

// POOL is a free data retrieval call binding the contract method 0x7535d246.
//
// Solidity: function POOL() view returns(address)
func (_AaveStata *AaveStataCaller) POOL(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "POOL")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// POOL is a free data retrieval call binding the contract method 0x7535d246.
//
// Solidity: function POOL() view returns(address)
func (_AaveStata *AaveStataSession) POOL() (common.Address, error) {
	return _AaveStata.Contract.POOL(&_AaveStata.CallOpts)
}

// POOL is a free data retrieval call binding the contract method 0x7535d246.
//
// Solidity: function POOL() view returns(address)
func (_AaveStata *AaveStataCallerSession) POOL() (common.Address, error) {
	return _AaveStata.Contract.POOL(&_AaveStata.CallOpts)
}

// STATICATOKENLMREVISION is a free data retrieval call binding the contract method 0xfa714610.
//
// Solidity: function STATIC__ATOKEN_LM_REVISION() view returns(uint256)
func (_AaveStata *AaveStataCaller) STATICATOKENLMREVISION(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "STATIC__ATOKEN_LM_REVISION")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// STATICATOKENLMREVISION is a free data retrieval call binding the contract method 0xfa714610.
//
// Solidity: function STATIC__ATOKEN_LM_REVISION() view returns(uint256)
func (_AaveStata *AaveStataSession) STATICATOKENLMREVISION() (*big.Int, error) {
	return _AaveStata.Contract.STATICATOKENLMREVISION(&_AaveStata.CallOpts)
}

// STATICATOKENLMREVISION is a free data retrieval call binding the contract method 0xfa714610.
//
// Solidity: function STATIC__ATOKEN_LM_REVISION() view returns(uint256)
func (_AaveStata *AaveStataCallerSession) STATICATOKENLMREVISION() (*big.Int, error) {
	return _AaveStata.Contract.STATICATOKENLMREVISION(&_AaveStata.CallOpts)
}

// AToken is a free data retrieval call binding the contract method 0xa0c1f15e.
//
// Solidity: function aToken() view returns(address)
func (_AaveStata *AaveStataCaller) AToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "aToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AToken is a free data retrieval call binding the contract method 0xa0c1f15e.
//
// Solidity: function aToken() view returns(address)
func (_AaveStata *AaveStataSession) AToken() (common.Address, error) {
	return _AaveStata.Contract.AToken(&_AaveStata.CallOpts)
}

// AToken is a free data retrieval call binding the contract method 0xa0c1f15e.
//
// Solidity: function aToken() view returns(address)
func (_AaveStata *AaveStataCallerSession) AToken() (common.Address, error) {
	return _AaveStata.Contract.AToken(&_AaveStata.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_AaveStata *AaveStataCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_AaveStata *AaveStataSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.Allowance(&_AaveStata.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.Allowance(&_AaveStata.CallOpts, arg0, arg1)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_AaveStata *AaveStataCaller) Asset(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "asset")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_AaveStata *AaveStataSession) Asset() (common.Address, error) {
	return _AaveStata.Contract.Asset(&_AaveStata.CallOpts)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_AaveStata *AaveStataCallerSession) Asset() (common.Address, error) {
	return _AaveStata.Contract.Asset(&_AaveStata.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_AaveStata *AaveStataCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_AaveStata *AaveStataSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.BalanceOf(&_AaveStata.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.BalanceOf(&_AaveStata.CallOpts, arg0)
}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataCaller) ConvertToAssets(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "convertToAssets", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataSession) ConvertToAssets(shares *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.ConvertToAssets(&_AaveStata.CallOpts, shares)
}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) ConvertToAssets(shares *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.ConvertToAssets(&_AaveStata.CallOpts, shares)
}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataCaller) ConvertToShares(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "convertToShares", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataSession) ConvertToShares(assets *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.ConvertToShares(&_AaveStata.CallOpts, assets)
}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) ConvertToShares(assets *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.ConvertToShares(&_AaveStata.CallOpts, assets)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AaveStata *AaveStataCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AaveStata *AaveStataSession) Decimals() (uint8, error) {
	return _AaveStata.Contract.Decimals(&_AaveStata.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AaveStata *AaveStataCallerSession) Decimals() (uint8, error) {
	return _AaveStata.Contract.Decimals(&_AaveStata.CallOpts)
}

// GetClaimableRewards is a free data retrieval call binding the contract method 0xf56f4f0f.
//
// Solidity: function getClaimableRewards(address user, address reward) view returns(uint256)
func (_AaveStata *AaveStataCaller) GetClaimableRewards(opts *bind.CallOpts, user common.Address, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "getClaimableRewards", user, reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetClaimableRewards is a free data retrieval call binding the contract method 0xf56f4f0f.
//
// Solidity: function getClaimableRewards(address user, address reward) view returns(uint256)
func (_AaveStata *AaveStataSession) GetClaimableRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetClaimableRewards(&_AaveStata.CallOpts, user, reward)
}

// GetClaimableRewards is a free data retrieval call binding the contract method 0xf56f4f0f.
//
// Solidity: function getClaimableRewards(address user, address reward) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) GetClaimableRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetClaimableRewards(&_AaveStata.CallOpts, user, reward)
}

// GetCurrentRewardsIndex is a free data retrieval call binding the contract method 0xde9cee98.
//
// Solidity: function getCurrentRewardsIndex(address reward) view returns(uint256)
func (_AaveStata *AaveStataCaller) GetCurrentRewardsIndex(opts *bind.CallOpts, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "getCurrentRewardsIndex", reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrentRewardsIndex is a free data retrieval call binding the contract method 0xde9cee98.
//
// Solidity: function getCurrentRewardsIndex(address reward) view returns(uint256)
func (_AaveStata *AaveStataSession) GetCurrentRewardsIndex(reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetCurrentRewardsIndex(&_AaveStata.CallOpts, reward)
}

// GetCurrentRewardsIndex is a free data retrieval call binding the contract method 0xde9cee98.
//
// Solidity: function getCurrentRewardsIndex(address reward) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) GetCurrentRewardsIndex(reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetCurrentRewardsIndex(&_AaveStata.CallOpts, reward)
}

// GetStaticATokens is a free data retrieval call binding the contract method 0xa09aa4a7.
//
// Solidity: function getStaticATokens() view returns(address[])
func (_AaveStata *AaveStataCaller) GetStaticATokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "getStaticATokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetStaticATokens is a free data retrieval call binding the contract method 0xa09aa4a7.
//
// Solidity: function getStaticATokens() view returns(address[])
func (_AaveStata *AaveStataSession) GetStaticATokens() ([]common.Address, error) {
	return _AaveStata.Contract.GetStaticATokens(&_AaveStata.CallOpts)
}

// GetStaticATokens is a free data retrieval call binding the contract method 0xa09aa4a7.
//
// Solidity: function getStaticATokens() view returns(address[])
func (_AaveStata *AaveStataCallerSession) GetStaticATokens() ([]common.Address, error) {
	return _AaveStata.Contract.GetStaticATokens(&_AaveStata.CallOpts)
}

// GetTotalClaimableRewards is a free data retrieval call binding the contract method 0x60d8fdd8.
//
// Solidity: function getTotalClaimableRewards(address reward) view returns(uint256)
func (_AaveStata *AaveStataCaller) GetTotalClaimableRewards(opts *bind.CallOpts, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "getTotalClaimableRewards", reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalClaimableRewards is a free data retrieval call binding the contract method 0x60d8fdd8.
//
// Solidity: function getTotalClaimableRewards(address reward) view returns(uint256)
func (_AaveStata *AaveStataSession) GetTotalClaimableRewards(reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetTotalClaimableRewards(&_AaveStata.CallOpts, reward)
}

// GetTotalClaimableRewards is a free data retrieval call binding the contract method 0x60d8fdd8.
//
// Solidity: function getTotalClaimableRewards(address reward) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) GetTotalClaimableRewards(reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetTotalClaimableRewards(&_AaveStata.CallOpts, reward)
}

// GetUnclaimedRewards is a free data retrieval call binding the contract method 0x86894b29.
//
// Solidity: function getUnclaimedRewards(address user, address reward) view returns(uint256)
func (_AaveStata *AaveStataCaller) GetUnclaimedRewards(opts *bind.CallOpts, user common.Address, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "getUnclaimedRewards", user, reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUnclaimedRewards is a free data retrieval call binding the contract method 0x86894b29.
//
// Solidity: function getUnclaimedRewards(address user, address reward) view returns(uint256)
func (_AaveStata *AaveStataSession) GetUnclaimedRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetUnclaimedRewards(&_AaveStata.CallOpts, user, reward)
}

// GetUnclaimedRewards is a free data retrieval call binding the contract method 0x86894b29.
//
// Solidity: function getUnclaimedRewards(address user, address reward) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) GetUnclaimedRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStata.Contract.GetUnclaimedRewards(&_AaveStata.CallOpts, user, reward)
}

// IsRegisteredRewardToken is a free data retrieval call binding the contract method 0x6fe0b5a5.
//
// Solidity: function isRegisteredRewardToken(address reward) view returns(bool)
func (_AaveStata *AaveStataCaller) IsRegisteredRewardToken(opts *bind.CallOpts, reward common.Address) (bool, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "isRegisteredRewardToken", reward)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsRegisteredRewardToken is a free data retrieval call binding the contract method 0x6fe0b5a5.
//
// Solidity: function isRegisteredRewardToken(address reward) view returns(bool)
func (_AaveStata *AaveStataSession) IsRegisteredRewardToken(reward common.Address) (bool, error) {
	return _AaveStata.Contract.IsRegisteredRewardToken(&_AaveStata.CallOpts, reward)
}

// IsRegisteredRewardToken is a free data retrieval call binding the contract method 0x6fe0b5a5.
//
// Solidity: function isRegisteredRewardToken(address reward) view returns(bool)
func (_AaveStata *AaveStataCallerSession) IsRegisteredRewardToken(reward common.Address) (bool, error) {
	return _AaveStata.Contract.IsRegisteredRewardToken(&_AaveStata.CallOpts, reward)
}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_AaveStata *AaveStataCaller) MaxDeposit(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "maxDeposit", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_AaveStata *AaveStataSession) MaxDeposit(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxDeposit(&_AaveStata.CallOpts, arg0)
}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) MaxDeposit(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxDeposit(&_AaveStata.CallOpts, arg0)
}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_AaveStata *AaveStataCaller) MaxMint(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "maxMint", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_AaveStata *AaveStataSession) MaxMint(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxMint(&_AaveStata.CallOpts, arg0)
}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) MaxMint(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxMint(&_AaveStata.CallOpts, arg0)
}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address owner) view returns(uint256)
func (_AaveStata *AaveStataCaller) MaxRedeem(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "maxRedeem", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address owner) view returns(uint256)
func (_AaveStata *AaveStataSession) MaxRedeem(owner common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxRedeem(&_AaveStata.CallOpts, owner)
}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address owner) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) MaxRedeem(owner common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxRedeem(&_AaveStata.CallOpts, owner)
}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address owner) view returns(uint256)
func (_AaveStata *AaveStataCaller) MaxWithdraw(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "maxWithdraw", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address owner) view returns(uint256)
func (_AaveStata *AaveStataSession) MaxWithdraw(owner common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxWithdraw(&_AaveStata.CallOpts, owner)
}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address owner) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) MaxWithdraw(owner common.Address) (*big.Int, error) {
	return _AaveStata.Contract.MaxWithdraw(&_AaveStata.CallOpts, owner)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AaveStata *AaveStataCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AaveStata *AaveStataSession) Name() (string, error) {
	return _AaveStata.Contract.Name(&_AaveStata.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AaveStata *AaveStataCallerSession) Name() (string, error) {
	return _AaveStata.Contract.Name(&_AaveStata.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_AaveStata *AaveStataCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_AaveStata *AaveStataSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.Nonces(&_AaveStata.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _AaveStata.Contract.Nonces(&_AaveStata.CallOpts, arg0)
}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataCaller) PreviewDeposit(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "previewDeposit", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataSession) PreviewDeposit(assets *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewDeposit(&_AaveStata.CallOpts, assets)
}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) PreviewDeposit(assets *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewDeposit(&_AaveStata.CallOpts, assets)
}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataCaller) PreviewMint(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "previewMint", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataSession) PreviewMint(shares *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewMint(&_AaveStata.CallOpts, shares)
}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) PreviewMint(shares *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewMint(&_AaveStata.CallOpts, shares)
}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataCaller) PreviewRedeem(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "previewRedeem", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataSession) PreviewRedeem(shares *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewRedeem(&_AaveStata.CallOpts, shares)
}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 shares) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) PreviewRedeem(shares *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewRedeem(&_AaveStata.CallOpts, shares)
}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataCaller) PreviewWithdraw(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "previewWithdraw", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataSession) PreviewWithdraw(assets *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewWithdraw(&_AaveStata.CallOpts, assets)
}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 assets) view returns(uint256)
func (_AaveStata *AaveStataCallerSession) PreviewWithdraw(assets *big.Int) (*big.Int, error) {
	return _AaveStata.Contract.PreviewWithdraw(&_AaveStata.CallOpts, assets)
}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_AaveStata *AaveStataCaller) Rate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "rate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_AaveStata *AaveStataSession) Rate() (*big.Int, error) {
	return _AaveStata.Contract.Rate(&_AaveStata.CallOpts)
}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_AaveStata *AaveStataCallerSession) Rate() (*big.Int, error) {
	return _AaveStata.Contract.Rate(&_AaveStata.CallOpts)
}

// RewardTokens is a free data retrieval call binding the contract method 0xc2b18aa0.
//
// Solidity: function rewardTokens() view returns(address[])
func (_AaveStata *AaveStataCaller) RewardTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "rewardTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// RewardTokens is a free data retrieval call binding the contract method 0xc2b18aa0.
//
// Solidity: function rewardTokens() view returns(address[])
func (_AaveStata *AaveStataSession) RewardTokens() ([]common.Address, error) {
	return _AaveStata.Contract.RewardTokens(&_AaveStata.CallOpts)
}

// RewardTokens is a free data retrieval call binding the contract method 0xc2b18aa0.
//
// Solidity: function rewardTokens() view returns(address[])
func (_AaveStata *AaveStataCallerSession) RewardTokens() ([]common.Address, error) {
	return _AaveStata.Contract.RewardTokens(&_AaveStata.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_AaveStata *AaveStataCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_AaveStata *AaveStataSession) Symbol() (string, error) {
	return _AaveStata.Contract.Symbol(&_AaveStata.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_AaveStata *AaveStataCallerSession) Symbol() (string, error) {
	return _AaveStata.Contract.Symbol(&_AaveStata.CallOpts)
}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256)
func (_AaveStata *AaveStataCaller) TotalAssets(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "totalAssets")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256)
func (_AaveStata *AaveStataSession) TotalAssets() (*big.Int, error) {
	return _AaveStata.Contract.TotalAssets(&_AaveStata.CallOpts)
}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256)
func (_AaveStata *AaveStataCallerSession) TotalAssets() (*big.Int, error) {
	return _AaveStata.Contract.TotalAssets(&_AaveStata.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_AaveStata *AaveStataCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStata.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_AaveStata *AaveStataSession) TotalSupply() (*big.Int, error) {
	return _AaveStata.Contract.TotalSupply(&_AaveStata.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_AaveStata *AaveStataCallerSession) TotalSupply() (*big.Int, error) {
	return _AaveStata.Contract.TotalSupply(&_AaveStata.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_AaveStata *AaveStataTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_AaveStata *AaveStataSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.Contract.Approve(&_AaveStata.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_AaveStata *AaveStataTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.Contract.Approve(&_AaveStata.TransactOpts, spender, amount)
}

// ClaimRewards is a paid mutator transaction binding the contract method 0x2026ffa3.
//
// Solidity: function claimRewards(address receiver, address[] rewards) returns()
func (_AaveStata *AaveStataTransactor) ClaimRewards(opts *bind.TransactOpts, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "claimRewards", receiver, rewards)
}

// ClaimRewards is a paid mutator transaction binding the contract method 0x2026ffa3.
//
// Solidity: function claimRewards(address receiver, address[] rewards) returns()
func (_AaveStata *AaveStataSession) ClaimRewards(receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.ClaimRewards(&_AaveStata.TransactOpts, receiver, rewards)
}

// ClaimRewards is a paid mutator transaction binding the contract method 0x2026ffa3.
//
// Solidity: function claimRewards(address receiver, address[] rewards) returns()
func (_AaveStata *AaveStataTransactorSession) ClaimRewards(receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.ClaimRewards(&_AaveStata.TransactOpts, receiver, rewards)
}

// ClaimRewardsOnBehalf is a paid mutator transaction binding the contract method 0xee0fc6d3.
//
// Solidity: function claimRewardsOnBehalf(address onBehalfOf, address receiver, address[] rewards) returns()
func (_AaveStata *AaveStataTransactor) ClaimRewardsOnBehalf(opts *bind.TransactOpts, onBehalfOf common.Address, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "claimRewardsOnBehalf", onBehalfOf, receiver, rewards)
}

// ClaimRewardsOnBehalf is a paid mutator transaction binding the contract method 0xee0fc6d3.
//
// Solidity: function claimRewardsOnBehalf(address onBehalfOf, address receiver, address[] rewards) returns()
func (_AaveStata *AaveStataSession) ClaimRewardsOnBehalf(onBehalfOf common.Address, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.ClaimRewardsOnBehalf(&_AaveStata.TransactOpts, onBehalfOf, receiver, rewards)
}

// ClaimRewardsOnBehalf is a paid mutator transaction binding the contract method 0xee0fc6d3.
//
// Solidity: function claimRewardsOnBehalf(address onBehalfOf, address receiver, address[] rewards) returns()
func (_AaveStata *AaveStataTransactorSession) ClaimRewardsOnBehalf(onBehalfOf common.Address, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.ClaimRewardsOnBehalf(&_AaveStata.TransactOpts, onBehalfOf, receiver, rewards)
}

// ClaimRewardsToSelf is a paid mutator transaction binding the contract method 0x8daaf5aa.
//
// Solidity: function claimRewardsToSelf(address[] rewards) returns()
func (_AaveStata *AaveStataTransactor) ClaimRewardsToSelf(opts *bind.TransactOpts, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "claimRewardsToSelf", rewards)
}

// ClaimRewardsToSelf is a paid mutator transaction binding the contract method 0x8daaf5aa.
//
// Solidity: function claimRewardsToSelf(address[] rewards) returns()
func (_AaveStata *AaveStataSession) ClaimRewardsToSelf(rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.ClaimRewardsToSelf(&_AaveStata.TransactOpts, rewards)
}

// ClaimRewardsToSelf is a paid mutator transaction binding the contract method 0x8daaf5aa.
//
// Solidity: function claimRewardsToSelf(address[] rewards) returns()
func (_AaveStata *AaveStataTransactorSession) ClaimRewardsToSelf(rewards []common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.ClaimRewardsToSelf(&_AaveStata.TransactOpts, rewards)
}

// CollectAndUpdateRewards is a paid mutator transaction binding the contract method 0xbcd17848.
//
// Solidity: function collectAndUpdateRewards(address reward) returns(uint256)
func (_AaveStata *AaveStataTransactor) CollectAndUpdateRewards(opts *bind.TransactOpts, reward common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "collectAndUpdateRewards", reward)
}

// CollectAndUpdateRewards is a paid mutator transaction binding the contract method 0xbcd17848.
//
// Solidity: function collectAndUpdateRewards(address reward) returns(uint256)
func (_AaveStata *AaveStataSession) CollectAndUpdateRewards(reward common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.CollectAndUpdateRewards(&_AaveStata.TransactOpts, reward)
}

// CollectAndUpdateRewards is a paid mutator transaction binding the contract method 0xbcd17848.
//
// Solidity: function collectAndUpdateRewards(address reward) returns(uint256)
func (_AaveStata *AaveStataTransactorSession) CollectAndUpdateRewards(reward common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.CollectAndUpdateRewards(&_AaveStata.TransactOpts, reward)
}

// Deposit is a paid mutator transaction binding the contract method 0x273cd895.
//
// Solidity: function deposit(uint256 assets, address receiver, uint16 referralCode, bool depositToAave) returns(uint256)
func (_AaveStata *AaveStataTransactor) Deposit(opts *bind.TransactOpts, assets *big.Int, receiver common.Address, referralCode uint16, depositToAave bool) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "deposit", assets, receiver, referralCode, depositToAave)
}

// Deposit is a paid mutator transaction binding the contract method 0x273cd895.
//
// Solidity: function deposit(uint256 assets, address receiver, uint16 referralCode, bool depositToAave) returns(uint256)
func (_AaveStata *AaveStataSession) Deposit(assets *big.Int, receiver common.Address, referralCode uint16, depositToAave bool) (*types.Transaction, error) {
	return _AaveStata.Contract.Deposit(&_AaveStata.TransactOpts, assets, receiver, referralCode, depositToAave)
}

// Deposit is a paid mutator transaction binding the contract method 0x273cd895.
//
// Solidity: function deposit(uint256 assets, address receiver, uint16 referralCode, bool depositToAave) returns(uint256)
func (_AaveStata *AaveStataTransactorSession) Deposit(assets *big.Int, receiver common.Address, referralCode uint16, depositToAave bool) (*types.Transaction, error) {
	return _AaveStata.Contract.Deposit(&_AaveStata.TransactOpts, assets, receiver, referralCode, depositToAave)
}

// Deposit0 is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 assets, address receiver) returns(uint256)
func (_AaveStata *AaveStataTransactor) Deposit0(opts *bind.TransactOpts, assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "deposit0", assets, receiver)
}

// Deposit0 is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 assets, address receiver) returns(uint256)
func (_AaveStata *AaveStataSession) Deposit0(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Deposit0(&_AaveStata.TransactOpts, assets, receiver)
}

// Deposit0 is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 assets, address receiver) returns(uint256)
func (_AaveStata *AaveStataTransactorSession) Deposit0(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Deposit0(&_AaveStata.TransactOpts, assets, receiver)
}

// Initialize is a paid mutator transaction binding the contract method 0x90657147.
//
// Solidity: function initialize(address newAToken, string staticATokenName, string staticATokenSymbol) returns()
func (_AaveStata *AaveStataTransactor) Initialize(opts *bind.TransactOpts, newAToken common.Address, staticATokenName string, staticATokenSymbol string) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "initialize", newAToken, staticATokenName, staticATokenSymbol)
}

// Initialize is a paid mutator transaction binding the contract method 0x90657147.
//
// Solidity: function initialize(address newAToken, string staticATokenName, string staticATokenSymbol) returns()
func (_AaveStata *AaveStataSession) Initialize(newAToken common.Address, staticATokenName string, staticATokenSymbol string) (*types.Transaction, error) {
	return _AaveStata.Contract.Initialize(&_AaveStata.TransactOpts, newAToken, staticATokenName, staticATokenSymbol)
}

// Initialize is a paid mutator transaction binding the contract method 0x90657147.
//
// Solidity: function initialize(address newAToken, string staticATokenName, string staticATokenSymbol) returns()
func (_AaveStata *AaveStataTransactorSession) Initialize(newAToken common.Address, staticATokenName string, staticATokenSymbol string) (*types.Transaction, error) {
	return _AaveStata.Contract.Initialize(&_AaveStata.TransactOpts, newAToken, staticATokenName, staticATokenSymbol)
}

// MetaDeposit is a paid mutator transaction binding the contract method 0xea9be77c.
//
// Solidity: function metaDeposit(address depositor, address receiver, uint256 assets, uint16 referralCode, bool depositToAave, uint256 deadline, (address,address,uint256,uint256,uint8,bytes32,bytes32) permit, (uint8,bytes32,bytes32) sigParams) returns(uint256)
func (_AaveStata *AaveStataTransactor) MetaDeposit(opts *bind.TransactOpts, depositor common.Address, receiver common.Address, assets *big.Int, referralCode uint16, depositToAave bool, deadline *big.Int, permit IStaticATokenLMPermitParams, sigParams IStaticATokenLMSignatureParams) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "metaDeposit", depositor, receiver, assets, referralCode, depositToAave, deadline, permit, sigParams)
}

// MetaDeposit is a paid mutator transaction binding the contract method 0xea9be77c.
//
// Solidity: function metaDeposit(address depositor, address receiver, uint256 assets, uint16 referralCode, bool depositToAave, uint256 deadline, (address,address,uint256,uint256,uint8,bytes32,bytes32) permit, (uint8,bytes32,bytes32) sigParams) returns(uint256)
func (_AaveStata *AaveStataSession) MetaDeposit(depositor common.Address, receiver common.Address, assets *big.Int, referralCode uint16, depositToAave bool, deadline *big.Int, permit IStaticATokenLMPermitParams, sigParams IStaticATokenLMSignatureParams) (*types.Transaction, error) {
	return _AaveStata.Contract.MetaDeposit(&_AaveStata.TransactOpts, depositor, receiver, assets, referralCode, depositToAave, deadline, permit, sigParams)
}

// MetaDeposit is a paid mutator transaction binding the contract method 0xea9be77c.
//
// Solidity: function metaDeposit(address depositor, address receiver, uint256 assets, uint16 referralCode, bool depositToAave, uint256 deadline, (address,address,uint256,uint256,uint8,bytes32,bytes32) permit, (uint8,bytes32,bytes32) sigParams) returns(uint256)
func (_AaveStata *AaveStataTransactorSession) MetaDeposit(depositor common.Address, receiver common.Address, assets *big.Int, referralCode uint16, depositToAave bool, deadline *big.Int, permit IStaticATokenLMPermitParams, sigParams IStaticATokenLMSignatureParams) (*types.Transaction, error) {
	return _AaveStata.Contract.MetaDeposit(&_AaveStata.TransactOpts, depositor, receiver, assets, referralCode, depositToAave, deadline, permit, sigParams)
}

// MetaWithdraw is a paid mutator transaction binding the contract method 0x60266557.
//
// Solidity: function metaWithdraw(address owner, address receiver, uint256 shares, uint256 assets, bool withdrawFromAave, uint256 deadline, (uint8,bytes32,bytes32) sigParams) returns(uint256, uint256)
func (_AaveStata *AaveStataTransactor) MetaWithdraw(opts *bind.TransactOpts, owner common.Address, receiver common.Address, shares *big.Int, assets *big.Int, withdrawFromAave bool, deadline *big.Int, sigParams IStaticATokenLMSignatureParams) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "metaWithdraw", owner, receiver, shares, assets, withdrawFromAave, deadline, sigParams)
}

// MetaWithdraw is a paid mutator transaction binding the contract method 0x60266557.
//
// Solidity: function metaWithdraw(address owner, address receiver, uint256 shares, uint256 assets, bool withdrawFromAave, uint256 deadline, (uint8,bytes32,bytes32) sigParams) returns(uint256, uint256)
func (_AaveStata *AaveStataSession) MetaWithdraw(owner common.Address, receiver common.Address, shares *big.Int, assets *big.Int, withdrawFromAave bool, deadline *big.Int, sigParams IStaticATokenLMSignatureParams) (*types.Transaction, error) {
	return _AaveStata.Contract.MetaWithdraw(&_AaveStata.TransactOpts, owner, receiver, shares, assets, withdrawFromAave, deadline, sigParams)
}

// MetaWithdraw is a paid mutator transaction binding the contract method 0x60266557.
//
// Solidity: function metaWithdraw(address owner, address receiver, uint256 shares, uint256 assets, bool withdrawFromAave, uint256 deadline, (uint8,bytes32,bytes32) sigParams) returns(uint256, uint256)
func (_AaveStata *AaveStataTransactorSession) MetaWithdraw(owner common.Address, receiver common.Address, shares *big.Int, assets *big.Int, withdrawFromAave bool, deadline *big.Int, sigParams IStaticATokenLMSignatureParams) (*types.Transaction, error) {
	return _AaveStata.Contract.MetaWithdraw(&_AaveStata.TransactOpts, owner, receiver, shares, assets, withdrawFromAave, deadline, sigParams)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 shares, address receiver) returns(uint256)
func (_AaveStata *AaveStataTransactor) Mint(opts *bind.TransactOpts, shares *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "mint", shares, receiver)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 shares, address receiver) returns(uint256)
func (_AaveStata *AaveStataSession) Mint(shares *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Mint(&_AaveStata.TransactOpts, shares, receiver)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 shares, address receiver) returns(uint256)
func (_AaveStata *AaveStataTransactorSession) Mint(shares *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Mint(&_AaveStata.TransactOpts, shares, receiver)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AaveStata *AaveStataTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AaveStata *AaveStataSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AaveStata.Contract.Permit(&_AaveStata.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AaveStata *AaveStataTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AaveStata.Contract.Permit(&_AaveStata.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStata *AaveStataTransactor) Redeem(opts *bind.TransactOpts, shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "redeem", shares, receiver, owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStata *AaveStataSession) Redeem(shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Redeem(&_AaveStata.TransactOpts, shares, receiver, owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStata *AaveStataTransactorSession) Redeem(shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Redeem(&_AaveStata.TransactOpts, shares, receiver, owner)
}

// Redeem0 is a paid mutator transaction binding the contract method 0xbe4a0a14.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner, bool withdrawFromAave) returns(uint256, uint256)
func (_AaveStata *AaveStataTransactor) Redeem0(opts *bind.TransactOpts, shares *big.Int, receiver common.Address, owner common.Address, withdrawFromAave bool) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "redeem0", shares, receiver, owner, withdrawFromAave)
}

// Redeem0 is a paid mutator transaction binding the contract method 0xbe4a0a14.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner, bool withdrawFromAave) returns(uint256, uint256)
func (_AaveStata *AaveStataSession) Redeem0(shares *big.Int, receiver common.Address, owner common.Address, withdrawFromAave bool) (*types.Transaction, error) {
	return _AaveStata.Contract.Redeem0(&_AaveStata.TransactOpts, shares, receiver, owner, withdrawFromAave)
}

// Redeem0 is a paid mutator transaction binding the contract method 0xbe4a0a14.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner, bool withdrawFromAave) returns(uint256, uint256)
func (_AaveStata *AaveStataTransactorSession) Redeem0(shares *big.Int, receiver common.Address, owner common.Address, withdrawFromAave bool) (*types.Transaction, error) {
	return _AaveStata.Contract.Redeem0(&_AaveStata.TransactOpts, shares, receiver, owner, withdrawFromAave)
}

// RefreshRewardTokens is a paid mutator transaction binding the contract method 0x2f813b0d.
//
// Solidity: function refreshRewardTokens() returns()
func (_AaveStata *AaveStataTransactor) RefreshRewardTokens(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "refreshRewardTokens")
}

// RefreshRewardTokens is a paid mutator transaction binding the contract method 0x2f813b0d.
//
// Solidity: function refreshRewardTokens() returns()
func (_AaveStata *AaveStataSession) RefreshRewardTokens() (*types.Transaction, error) {
	return _AaveStata.Contract.RefreshRewardTokens(&_AaveStata.TransactOpts)
}

// RefreshRewardTokens is a paid mutator transaction binding the contract method 0x2f813b0d.
//
// Solidity: function refreshRewardTokens() returns()
func (_AaveStata *AaveStataTransactorSession) RefreshRewardTokens() (*types.Transaction, error) {
	return _AaveStata.Contract.RefreshRewardTokens(&_AaveStata.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_AaveStata *AaveStataTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_AaveStata *AaveStataSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.Contract.Transfer(&_AaveStata.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_AaveStata *AaveStataTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.Contract.Transfer(&_AaveStata.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_AaveStata *AaveStataTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_AaveStata *AaveStataSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.Contract.TransferFrom(&_AaveStata.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_AaveStata *AaveStataTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStata.Contract.TransferFrom(&_AaveStata.TransactOpts, from, to, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 assets, address receiver, address owner) returns(uint256)
func (_AaveStata *AaveStataTransactor) Withdraw(opts *bind.TransactOpts, assets *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStata.contract.Transact(opts, "withdraw", assets, receiver, owner)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 assets, address receiver, address owner) returns(uint256)
func (_AaveStata *AaveStataSession) Withdraw(assets *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Withdraw(&_AaveStata.TransactOpts, assets, receiver, owner)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 assets, address receiver, address owner) returns(uint256)
func (_AaveStata *AaveStataTransactorSession) Withdraw(assets *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStata.Contract.Withdraw(&_AaveStata.TransactOpts, assets, receiver, owner)
}

// AaveStataApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the AaveStata contract.
type AaveStataApprovalIterator struct {
	Event *AaveStataApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataApproval represents a Approval event raised by the AaveStata contract.
type AaveStataApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_AaveStata *AaveStataFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*AaveStataApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataApprovalIterator{contract: _AaveStata.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_AaveStata *AaveStataFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *AaveStataApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataApproval)
				if err := _AaveStata.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_AaveStata *AaveStataFilterer) ParseApproval(log types.Log) (*AaveStataApproval, error) {
	event := new(AaveStataApproval)
	if err := _AaveStata.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the AaveStata contract.
type AaveStataDepositIterator struct {
	Event *AaveStataDeposit // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataDeposit)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataDeposit)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataDeposit represents a Deposit event raised by the AaveStata contract.
type AaveStataDeposit struct {
	Sender common.Address
	Owner  common.Address
	Assets *big.Int
	Shares *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStata *AaveStataFilterer) FilterDeposit(opts *bind.FilterOpts, sender []common.Address, owner []common.Address) (*AaveStataDepositIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "Deposit", senderRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataDepositIterator{contract: _AaveStata.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStata *AaveStataFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *AaveStataDeposit, sender []common.Address, owner []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "Deposit", senderRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataDeposit)
				if err := _AaveStata.contract.UnpackLog(event, "Deposit", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDeposit is a log parse operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStata *AaveStataFilterer) ParseDeposit(log types.Log) (*AaveStataDeposit, error) {
	event := new(AaveStataDeposit)
	if err := _AaveStata.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the AaveStata contract.
type AaveStataInitializedIterator struct {
	Event *AaveStataInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataInitialized represents a Initialized event raised by the AaveStata contract.
type AaveStataInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AaveStata *AaveStataFilterer) FilterInitialized(opts *bind.FilterOpts) (*AaveStataInitializedIterator, error) {

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AaveStataInitializedIterator{contract: _AaveStata.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AaveStata *AaveStataFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AaveStataInitialized) (event.Subscription, error) {

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataInitialized)
				if err := _AaveStata.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AaveStata *AaveStataFilterer) ParseInitialized(log types.Log) (*AaveStataInitialized, error) {
	event := new(AaveStataInitialized)
	if err := _AaveStata.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataInitialized0Iterator is returned from FilterInitialized0 and is used to iterate over the raw logs and unpacked data for Initialized0 events raised by the AaveStata contract.
type AaveStataInitialized0Iterator struct {
	Event *AaveStataInitialized0 // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataInitialized0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataInitialized0)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataInitialized0)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataInitialized0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataInitialized0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataInitialized0 represents a Initialized0 event raised by the AaveStata contract.
type AaveStataInitialized0 struct {
	AToken             common.Address
	StaticATokenName   string
	StaticATokenSymbol string
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterInitialized0 is a free log retrieval operation binding the contract event 0x82dfd53401a55bb491abcb3e7a97c99da1ed7eaffd89721d3e96e8e8ad4a692d.
//
// Solidity: event Initialized(address indexed aToken, string staticATokenName, string staticATokenSymbol)
func (_AaveStata *AaveStataFilterer) FilterInitialized0(opts *bind.FilterOpts, aToken []common.Address) (*AaveStataInitialized0Iterator, error) {

	var aTokenRule []interface{}
	for _, aTokenItem := range aToken {
		aTokenRule = append(aTokenRule, aTokenItem)
	}

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "Initialized0", aTokenRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataInitialized0Iterator{contract: _AaveStata.contract, event: "Initialized0", logs: logs, sub: sub}, nil
}

// WatchInitialized0 is a free log subscription operation binding the contract event 0x82dfd53401a55bb491abcb3e7a97c99da1ed7eaffd89721d3e96e8e8ad4a692d.
//
// Solidity: event Initialized(address indexed aToken, string staticATokenName, string staticATokenSymbol)
func (_AaveStata *AaveStataFilterer) WatchInitialized0(opts *bind.WatchOpts, sink chan<- *AaveStataInitialized0, aToken []common.Address) (event.Subscription, error) {

	var aTokenRule []interface{}
	for _, aTokenItem := range aToken {
		aTokenRule = append(aTokenRule, aTokenItem)
	}

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "Initialized0", aTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataInitialized0)
				if err := _AaveStata.contract.UnpackLog(event, "Initialized0", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized0 is a log parse operation binding the contract event 0x82dfd53401a55bb491abcb3e7a97c99da1ed7eaffd89721d3e96e8e8ad4a692d.
//
// Solidity: event Initialized(address indexed aToken, string staticATokenName, string staticATokenSymbol)
func (_AaveStata *AaveStataFilterer) ParseInitialized0(log types.Log) (*AaveStataInitialized0, error) {
	event := new(AaveStataInitialized0)
	if err := _AaveStata.contract.UnpackLog(event, "Initialized0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataRewardTokenRegisteredIterator is returned from FilterRewardTokenRegistered and is used to iterate over the raw logs and unpacked data for RewardTokenRegistered events raised by the AaveStata contract.
type AaveStataRewardTokenRegisteredIterator struct {
	Event *AaveStataRewardTokenRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataRewardTokenRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataRewardTokenRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataRewardTokenRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataRewardTokenRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataRewardTokenRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataRewardTokenRegistered represents a RewardTokenRegistered event raised by the AaveStata contract.
type AaveStataRewardTokenRegistered struct {
	Reward     common.Address
	StartIndex *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterRewardTokenRegistered is a free log retrieval operation binding the contract event 0xa8f4dd7e60441ca288d902a295362002a0255a46560b24825821b36716d6fe5b.
//
// Solidity: event RewardTokenRegistered(address indexed reward, uint256 startIndex)
func (_AaveStata *AaveStataFilterer) FilterRewardTokenRegistered(opts *bind.FilterOpts, reward []common.Address) (*AaveStataRewardTokenRegisteredIterator, error) {

	var rewardRule []interface{}
	for _, rewardItem := range reward {
		rewardRule = append(rewardRule, rewardItem)
	}

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "RewardTokenRegistered", rewardRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataRewardTokenRegisteredIterator{contract: _AaveStata.contract, event: "RewardTokenRegistered", logs: logs, sub: sub}, nil
}

// WatchRewardTokenRegistered is a free log subscription operation binding the contract event 0xa8f4dd7e60441ca288d902a295362002a0255a46560b24825821b36716d6fe5b.
//
// Solidity: event RewardTokenRegistered(address indexed reward, uint256 startIndex)
func (_AaveStata *AaveStataFilterer) WatchRewardTokenRegistered(opts *bind.WatchOpts, sink chan<- *AaveStataRewardTokenRegistered, reward []common.Address) (event.Subscription, error) {

	var rewardRule []interface{}
	for _, rewardItem := range reward {
		rewardRule = append(rewardRule, rewardItem)
	}

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "RewardTokenRegistered", rewardRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataRewardTokenRegistered)
				if err := _AaveStata.contract.UnpackLog(event, "RewardTokenRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRewardTokenRegistered is a log parse operation binding the contract event 0xa8f4dd7e60441ca288d902a295362002a0255a46560b24825821b36716d6fe5b.
//
// Solidity: event RewardTokenRegistered(address indexed reward, uint256 startIndex)
func (_AaveStata *AaveStataFilterer) ParseRewardTokenRegistered(log types.Log) (*AaveStataRewardTokenRegistered, error) {
	event := new(AaveStataRewardTokenRegistered)
	if err := _AaveStata.contract.UnpackLog(event, "RewardTokenRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataStaticTokenCreatedIterator is returned from FilterStaticTokenCreated and is used to iterate over the raw logs and unpacked data for StaticTokenCreated events raised by the AaveStata contract.
type AaveStataStaticTokenCreatedIterator struct {
	Event *AaveStataStaticTokenCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataStaticTokenCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataStaticTokenCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataStaticTokenCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataStaticTokenCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataStaticTokenCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataStaticTokenCreated represents a StaticTokenCreated event raised by the AaveStata contract.
type AaveStataStaticTokenCreated struct {
	StaticAToken common.Address
	Underlying   common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStaticTokenCreated is a free log retrieval operation binding the contract event 0x7397831292236fdc8043acf7b9d21183e46fd54f9b06bd34210068f95dd378d6.
//
// Solidity: event StaticTokenCreated(address indexed staticAToken, address indexed underlying)
func (_AaveStata *AaveStataFilterer) FilterStaticTokenCreated(opts *bind.FilterOpts, staticAToken []common.Address, underlying []common.Address) (*AaveStataStaticTokenCreatedIterator, error) {

	var staticATokenRule []interface{}
	for _, staticATokenItem := range staticAToken {
		staticATokenRule = append(staticATokenRule, staticATokenItem)
	}
	var underlyingRule []interface{}
	for _, underlyingItem := range underlying {
		underlyingRule = append(underlyingRule, underlyingItem)
	}

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "StaticTokenCreated", staticATokenRule, underlyingRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataStaticTokenCreatedIterator{contract: _AaveStata.contract, event: "StaticTokenCreated", logs: logs, sub: sub}, nil
}

// WatchStaticTokenCreated is a free log subscription operation binding the contract event 0x7397831292236fdc8043acf7b9d21183e46fd54f9b06bd34210068f95dd378d6.
//
// Solidity: event StaticTokenCreated(address indexed staticAToken, address indexed underlying)
func (_AaveStata *AaveStataFilterer) WatchStaticTokenCreated(opts *bind.WatchOpts, sink chan<- *AaveStataStaticTokenCreated, staticAToken []common.Address, underlying []common.Address) (event.Subscription, error) {

	var staticATokenRule []interface{}
	for _, staticATokenItem := range staticAToken {
		staticATokenRule = append(staticATokenRule, staticATokenItem)
	}
	var underlyingRule []interface{}
	for _, underlyingItem := range underlying {
		underlyingRule = append(underlyingRule, underlyingItem)
	}

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "StaticTokenCreated", staticATokenRule, underlyingRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataStaticTokenCreated)
				if err := _AaveStata.contract.UnpackLog(event, "StaticTokenCreated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStaticTokenCreated is a log parse operation binding the contract event 0x7397831292236fdc8043acf7b9d21183e46fd54f9b06bd34210068f95dd378d6.
//
// Solidity: event StaticTokenCreated(address indexed staticAToken, address indexed underlying)
func (_AaveStata *AaveStataFilterer) ParseStaticTokenCreated(log types.Log) (*AaveStataStaticTokenCreated, error) {
	event := new(AaveStataStaticTokenCreated)
	if err := _AaveStata.contract.UnpackLog(event, "StaticTokenCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the AaveStata contract.
type AaveStataTransferIterator struct {
	Event *AaveStataTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataTransfer represents a Transfer event raised by the AaveStata contract.
type AaveStataTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_AaveStata *AaveStataFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*AaveStataTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataTransferIterator{contract: _AaveStata.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_AaveStata *AaveStataFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *AaveStataTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataTransfer)
				if err := _AaveStata.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_AaveStata *AaveStataFilterer) ParseTransfer(log types.Log) (*AaveStataTransfer, error) {
	event := new(AaveStataTransfer)
	if err := _AaveStata.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the AaveStata contract.
type AaveStataWithdrawIterator struct {
	Event *AaveStataWithdraw // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AaveStataWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataWithdraw)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AaveStataWithdraw)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AaveStataWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataWithdraw represents a Withdraw event raised by the AaveStata contract.
type AaveStataWithdraw struct {
	Sender   common.Address
	Receiver common.Address
	Owner    common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStata *AaveStataFilterer) FilterWithdraw(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address, owner []common.Address) (*AaveStataWithdrawIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStata.contract.FilterLogs(opts, "Withdraw", senderRule, receiverRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataWithdrawIterator{contract: _AaveStata.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStata *AaveStataFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *AaveStataWithdraw, sender []common.Address, receiver []common.Address, owner []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStata.contract.WatchLogs(opts, "Withdraw", senderRule, receiverRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataWithdraw)
				if err := _AaveStata.contract.UnpackLog(event, "Withdraw", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdraw is a log parse operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStata *AaveStataFilterer) ParseWithdraw(log types.Log) (*AaveStataWithdraw, error) {
	event := new(AaveStataWithdraw)
	if err := _AaveStata.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
