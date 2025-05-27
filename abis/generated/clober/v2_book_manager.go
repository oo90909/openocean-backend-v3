// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package clober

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

// // IBookManagerBookKey is an auto generated low-level Go binding around an user-defined struct.
// type IBookManagerBookKey struct {
// 	Base        common.Address
// 	UnitSize    uint64
// 	Quote       common.Address
// 	MakerPolicy *big.Int
// 	Hooks       common.Address
// 	TakerPolicy *big.Int
// }

// IBookManagerCancelParams is an auto generated low-level Go binding around an user-defined struct.
type IBookManagerCancelParams struct {
	Id     *big.Int
	ToUnit uint64
}

// IBookManagerMakeParams is an auto generated low-level Go binding around an user-defined struct.
type IBookManagerMakeParams struct {
	Key      IBookManagerBookKey
	Tick     *big.Int
	Unit     uint64
	Provider common.Address
}

// IBookManagerOrderInfo is an auto generated low-level Go binding around an user-defined struct.
type IBookManagerOrderInfo struct {
	Provider  common.Address
	Open      uint64
	Claimable uint64
}

// IBookManagerTakeParams is an auto generated low-level Go binding around an user-defined struct.
type IBookManagerTakeParams struct {
	Key     IBookManagerBookKey
	Tick    *big.Int
	MaxUnit uint64
}

// CloberV2BookManagerMetaData contains all meta data concerning the CloberV2BookManager contract.
var CloberV2BookManagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"defaultProvider_\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"baseURI_\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"contractURI_\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"name_\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol_\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"BookNotOpened\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CurrencyNotSettled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ERC20TransferFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721IncorrectOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721InsufficientApproval\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOperator\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC721InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721NonexistentToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedHookCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"hooks\",\"type\":\"address\"}],\"name\":\"HookAddressNotValid\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidFeePolicy\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidHookResponse\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"InvalidProvider\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTick\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidUnitSize\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"locker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"hook\",\"type\":\"address\"}],\"name\":\"LockedBy\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NativeTransferFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PermitExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"value\",\"type\":\"int256\"}],\"name\":\"SafeCastOverflowedIntToUint\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintToInt\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"approved\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"OrderId\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"unit\",\"type\":\"uint64\"}],\"name\":\"Cancel\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"OrderId\",\"name\":\"orderId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"unit\",\"type\":\"uint64\"}],\"name\":\"Claim\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Collect\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"Delist\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"BookId\",\"name\":\"bookId\",\"type\":\"uint192\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orderIndex\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"unit\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"Make\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"indexed\":true,\"internalType\":\"Currency\",\"name\":\"base\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Currency\",\"name\":\"quote\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"unitSize\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"FeePolicy\",\"name\":\"makerPolicy\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"FeePolicy\",\"name\":\"takerPolicy\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"name\":\"Open\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newDefaultProvider\",\"type\":\"address\"}],\"name\":\"SetDefaultProvider\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"BookId\",\"name\":\"bookId\",\"type\":\"uint192\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"unit\",\"type\":\"uint64\"}],\"name\":\"Take\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"Whitelist\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PERMIT_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"OrderId\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"toUnit\",\"type\":\"uint64\"}],\"internalType\":\"structIBookManager.CancelParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"cancel\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"canceledAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"checkAuthorized\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"OrderId\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"claim\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"claimedAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"}],\"name\":\"collect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"contractURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultProvider\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"delist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"unitSize\",\"type\":\"uint64\"},{\"internalType\":\"Currency\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"makerPolicy\",\"type\":\"uint24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"takerPolicy\",\"type\":\"uint24\"}],\"internalType\":\"structIBookManager.BookKey\",\"name\":\"key\",\"type\":\"tuple\"}],\"name\":\"encodeBookKey\",\"outputs\":[{\"internalType\":\"BookId\",\"name\":\"\",\"type\":\"uint192\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"getApproved\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"}],\"name\":\"getBookKey\",\"outputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"unitSize\",\"type\":\"uint64\"},{\"internalType\":\"Currency\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"makerPolicy\",\"type\":\"uint24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"takerPolicy\",\"type\":\"uint24\"}],\"internalType\":\"structIBookManager.BookKey\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"locker\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"}],\"name\":\"getCurrencyDelta\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"getDepth\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"}],\"name\":\"getHighest\",\"outputs\":[{\"internalType\":\"Tick\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"}],\"name\":\"getLock\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLockData\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"OrderId\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"getOrder\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"open\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"claimable\",\"type\":\"uint64\"}],\"internalType\":\"structIBookManager.OrderInfo\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"}],\"name\":\"isEmpty\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"}],\"name\":\"isOpened\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"isWhitelisted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot\",\"type\":\"bytes32\"}],\"name\":\"load\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"value\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"startSlot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"nSlot\",\"type\":\"uint256\"}],\"name\":\"load\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"value\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"locker\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"lock\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"result\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"unitSize\",\"type\":\"uint64\"},{\"internalType\":\"Currency\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"makerPolicy\",\"type\":\"uint24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"takerPolicy\",\"type\":\"uint24\"}],\"internalType\":\"structIBookManager.BookKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint64\",\"name\":\"unit\",\"type\":\"uint64\"},{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"internalType\":\"structIBookManager.MakeParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"make\",\"outputs\":[{\"internalType\":\"OrderId\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"BookId\",\"name\":\"id\",\"type\":\"uint192\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"maxLessThan\",\"outputs\":[{\"internalType\":\"Tick\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"unitSize\",\"type\":\"uint64\"},{\"internalType\":\"Currency\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"makerPolicy\",\"type\":\"uint24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"takerPolicy\",\"type\":\"uint24\"}],\"internalType\":\"structIBookManager.BookKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"open\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ownerOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"}],\"name\":\"reservesOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newDefaultProvider\",\"type\":\"address\"}],\"name\":\"setDefaultProvider\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"}],\"name\":\"settle\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"paid\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"unitSize\",\"type\":\"uint64\"},{\"internalType\":\"Currency\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"makerPolicy\",\"type\":\"uint24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"FeePolicy\",\"name\":\"takerPolicy\",\"type\":\"uint24\"}],\"internalType\":\"structIBookManager.BookKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"Tick\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint64\",\"name\":\"maxUnit\",\"type\":\"uint64\"}],\"internalType\":\"structIBookManager.TakeParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"take\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"}],\"name\":\"tokenOwed\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"tokenURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"whitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// CloberV2BookManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use CloberV2BookManagerMetaData.ABI instead.
var CloberV2BookManagerABI = CloberV2BookManagerMetaData.ABI

// CloberV2BookManager is an auto generated Go binding around an Ethereum contract.
type CloberV2BookManager struct {
	CloberV2BookManagerCaller     // Read-only binding to the contract
	CloberV2BookManagerTransactor // Write-only binding to the contract
	CloberV2BookManagerFilterer   // Log filterer for contract events
}

// CloberV2BookManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type CloberV2BookManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2BookManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CloberV2BookManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2BookManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CloberV2BookManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CloberV2BookManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CloberV2BookManagerSession struct {
	Contract     *CloberV2BookManager // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// CloberV2BookManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CloberV2BookManagerCallerSession struct {
	Contract *CloberV2BookManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// CloberV2BookManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CloberV2BookManagerTransactorSession struct {
	Contract     *CloberV2BookManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// CloberV2BookManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type CloberV2BookManagerRaw struct {
	Contract *CloberV2BookManager // Generic contract binding to access the raw methods on
}

// CloberV2BookManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CloberV2BookManagerCallerRaw struct {
	Contract *CloberV2BookManagerCaller // Generic read-only contract binding to access the raw methods on
}

// CloberV2BookManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CloberV2BookManagerTransactorRaw struct {
	Contract *CloberV2BookManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCloberV2BookManager creates a new instance of CloberV2BookManager, bound to a specific deployed contract.
func NewCloberV2BookManager(address common.Address, backend bind.ContractBackend) (*CloberV2BookManager, error) {
	contract, err := bindCloberV2BookManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManager{CloberV2BookManagerCaller: CloberV2BookManagerCaller{contract: contract}, CloberV2BookManagerTransactor: CloberV2BookManagerTransactor{contract: contract}, CloberV2BookManagerFilterer: CloberV2BookManagerFilterer{contract: contract}}, nil
}

// NewCloberV2BookManagerCaller creates a new read-only instance of CloberV2BookManager, bound to a specific deployed contract.
func NewCloberV2BookManagerCaller(address common.Address, caller bind.ContractCaller) (*CloberV2BookManagerCaller, error) {
	contract, err := bindCloberV2BookManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerCaller{contract: contract}, nil
}

// NewCloberV2BookManagerTransactor creates a new write-only instance of CloberV2BookManager, bound to a specific deployed contract.
func NewCloberV2BookManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*CloberV2BookManagerTransactor, error) {
	contract, err := bindCloberV2BookManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerTransactor{contract: contract}, nil
}

// NewCloberV2BookManagerFilterer creates a new log filterer instance of CloberV2BookManager, bound to a specific deployed contract.
func NewCloberV2BookManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*CloberV2BookManagerFilterer, error) {
	contract, err := bindCloberV2BookManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerFilterer{contract: contract}, nil
}

// bindCloberV2BookManager binds a generic wrapper to an already deployed contract.
func bindCloberV2BookManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CloberV2BookManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CloberV2BookManager *CloberV2BookManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CloberV2BookManager.Contract.CloberV2BookManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CloberV2BookManager *CloberV2BookManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.CloberV2BookManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CloberV2BookManager *CloberV2BookManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.CloberV2BookManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CloberV2BookManager *CloberV2BookManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CloberV2BookManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CloberV2BookManager *CloberV2BookManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CloberV2BookManager *CloberV2BookManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_CloberV2BookManager *CloberV2BookManagerCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_CloberV2BookManager *CloberV2BookManagerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _CloberV2BookManager.Contract.DOMAINSEPARATOR(&_CloberV2BookManager.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _CloberV2BookManager.Contract.DOMAINSEPARATOR(&_CloberV2BookManager.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_CloberV2BookManager *CloberV2BookManagerCaller) PERMITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "PERMIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_CloberV2BookManager *CloberV2BookManagerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _CloberV2BookManager.Contract.PERMITTYPEHASH(&_CloberV2BookManager.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _CloberV2BookManager.Contract.PERMITTYPEHASH(&_CloberV2BookManager.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerCaller) BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "balanceOf", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.BalanceOf(&_CloberV2BookManager.CallOpts, owner)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.BalanceOf(&_CloberV2BookManager.CallOpts, owner)
}

// BaseURI is a free data retrieval call binding the contract method 0x6c0360eb.
//
// Solidity: function baseURI() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCaller) BaseURI(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "baseURI")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// BaseURI is a free data retrieval call binding the contract method 0x6c0360eb.
//
// Solidity: function baseURI() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerSession) BaseURI() (string, error) {
	return _CloberV2BookManager.Contract.BaseURI(&_CloberV2BookManager.CallOpts)
}

// BaseURI is a free data retrieval call binding the contract method 0x6c0360eb.
//
// Solidity: function baseURI() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) BaseURI() (string, error) {
	return _CloberV2BookManager.Contract.BaseURI(&_CloberV2BookManager.CallOpts)
}

// CheckAuthorized is a free data retrieval call binding the contract method 0x2f584a6d.
//
// Solidity: function checkAuthorized(address owner, address spender, uint256 tokenId) view returns()
func (_CloberV2BookManager *CloberV2BookManagerCaller) CheckAuthorized(opts *bind.CallOpts, owner common.Address, spender common.Address, tokenId *big.Int) error {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "checkAuthorized", owner, spender, tokenId)

	if err != nil {
		return err
	}

	return err

}

// CheckAuthorized is a free data retrieval call binding the contract method 0x2f584a6d.
//
// Solidity: function checkAuthorized(address owner, address spender, uint256 tokenId) view returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) CheckAuthorized(owner common.Address, spender common.Address, tokenId *big.Int) error {
	return _CloberV2BookManager.Contract.CheckAuthorized(&_CloberV2BookManager.CallOpts, owner, spender, tokenId)
}

// CheckAuthorized is a free data retrieval call binding the contract method 0x2f584a6d.
//
// Solidity: function checkAuthorized(address owner, address spender, uint256 tokenId) view returns()
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) CheckAuthorized(owner common.Address, spender common.Address, tokenId *big.Int) error {
	return _CloberV2BookManager.Contract.CheckAuthorized(&_CloberV2BookManager.CallOpts, owner, spender, tokenId)
}

// ContractURI is a free data retrieval call binding the contract method 0xe8a3d485.
//
// Solidity: function contractURI() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCaller) ContractURI(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "contractURI")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// ContractURI is a free data retrieval call binding the contract method 0xe8a3d485.
//
// Solidity: function contractURI() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerSession) ContractURI() (string, error) {
	return _CloberV2BookManager.Contract.ContractURI(&_CloberV2BookManager.CallOpts)
}

// ContractURI is a free data retrieval call binding the contract method 0xe8a3d485.
//
// Solidity: function contractURI() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) ContractURI() (string, error) {
	return _CloberV2BookManager.Contract.ContractURI(&_CloberV2BookManager.CallOpts)
}

// DefaultProvider is a free data retrieval call binding the contract method 0xd83747e8.
//
// Solidity: function defaultProvider() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCaller) DefaultProvider(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "defaultProvider")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DefaultProvider is a free data retrieval call binding the contract method 0xd83747e8.
//
// Solidity: function defaultProvider() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerSession) DefaultProvider() (common.Address, error) {
	return _CloberV2BookManager.Contract.DefaultProvider(&_CloberV2BookManager.CallOpts)
}

// DefaultProvider is a free data retrieval call binding the contract method 0xd83747e8.
//
// Solidity: function defaultProvider() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) DefaultProvider() (common.Address, error) {
	return _CloberV2BookManager.Contract.DefaultProvider(&_CloberV2BookManager.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_CloberV2BookManager *CloberV2BookManagerCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_CloberV2BookManager *CloberV2BookManagerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _CloberV2BookManager.Contract.Eip712Domain(&_CloberV2BookManager.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _CloberV2BookManager.Contract.Eip712Domain(&_CloberV2BookManager.CallOpts)
}

// EncodeBookKey is a free data retrieval call binding the contract method 0x1ff63f93.
//
// Solidity: function encodeBookKey((address,uint64,address,uint24,address,uint24) key) pure returns(uint192)
func (_CloberV2BookManager *CloberV2BookManagerCaller) EncodeBookKey(opts *bind.CallOpts, key IBookManagerBookKey) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "encodeBookKey", key)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EncodeBookKey is a free data retrieval call binding the contract method 0x1ff63f93.
//
// Solidity: function encodeBookKey((address,uint64,address,uint24,address,uint24) key) pure returns(uint192)
func (_CloberV2BookManager *CloberV2BookManagerSession) EncodeBookKey(key IBookManagerBookKey) (*big.Int, error) {
	return _CloberV2BookManager.Contract.EncodeBookKey(&_CloberV2BookManager.CallOpts, key)
}

// EncodeBookKey is a free data retrieval call binding the contract method 0x1ff63f93.
//
// Solidity: function encodeBookKey((address,uint64,address,uint24,address,uint24) key) pure returns(uint192)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) EncodeBookKey(key IBookManagerBookKey) (*big.Int, error) {
	return _CloberV2BookManager.Contract.EncodeBookKey(&_CloberV2BookManager.CallOpts, key)
}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetApproved(opts *bind.CallOpts, tokenId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getApproved", tokenId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerSession) GetApproved(tokenId *big.Int) (common.Address, error) {
	return _CloberV2BookManager.Contract.GetApproved(&_CloberV2BookManager.CallOpts, tokenId)
}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetApproved(tokenId *big.Int) (common.Address, error) {
	return _CloberV2BookManager.Contract.GetApproved(&_CloberV2BookManager.CallOpts, tokenId)
}

// GetBookKey is a free data retrieval call binding the contract method 0x9b22917d.
//
// Solidity: function getBookKey(uint192 id) view returns((address,uint64,address,uint24,address,uint24))
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetBookKey(opts *bind.CallOpts, id *big.Int) (IBookManagerBookKey, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getBookKey", id)

	if err != nil {
		return *new(IBookManagerBookKey), err
	}

	out0 := *abi.ConvertType(out[0], new(IBookManagerBookKey)).(*IBookManagerBookKey)

	return out0, err

}

// GetBookKey is a free data retrieval call binding the contract method 0x9b22917d.
//
// Solidity: function getBookKey(uint192 id) view returns((address,uint64,address,uint24,address,uint24))
func (_CloberV2BookManager *CloberV2BookManagerSession) GetBookKey(id *big.Int) (IBookManagerBookKey, error) {
	return _CloberV2BookManager.Contract.GetBookKey(&_CloberV2BookManager.CallOpts, id)
}

// GetBookKey is a free data retrieval call binding the contract method 0x9b22917d.
//
// Solidity: function getBookKey(uint192 id) view returns((address,uint64,address,uint24,address,uint24))
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetBookKey(id *big.Int) (IBookManagerBookKey, error) {
	return _CloberV2BookManager.Contract.GetBookKey(&_CloberV2BookManager.CallOpts, id)
}

// GetCurrencyDelta is a free data retrieval call binding the contract method 0x9611cf6c.
//
// Solidity: function getCurrencyDelta(address locker, address currency) view returns(int256)
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetCurrencyDelta(opts *bind.CallOpts, locker common.Address, currency common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getCurrencyDelta", locker, currency)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrencyDelta is a free data retrieval call binding the contract method 0x9611cf6c.
//
// Solidity: function getCurrencyDelta(address locker, address currency) view returns(int256)
func (_CloberV2BookManager *CloberV2BookManagerSession) GetCurrencyDelta(locker common.Address, currency common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.GetCurrencyDelta(&_CloberV2BookManager.CallOpts, locker, currency)
}

// GetCurrencyDelta is a free data retrieval call binding the contract method 0x9611cf6c.
//
// Solidity: function getCurrencyDelta(address locker, address currency) view returns(int256)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetCurrencyDelta(locker common.Address, currency common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.GetCurrencyDelta(&_CloberV2BookManager.CallOpts, locker, currency)
}

// GetDepth is a free data retrieval call binding the contract method 0x41a8bb88.
//
// Solidity: function getDepth(uint192 id, int24 tick) view returns(uint64)
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetDepth(opts *bind.CallOpts, id *big.Int, tick *big.Int) (uint64, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getDepth", id, tick)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetDepth is a free data retrieval call binding the contract method 0x41a8bb88.
//
// Solidity: function getDepth(uint192 id, int24 tick) view returns(uint64)
func (_CloberV2BookManager *CloberV2BookManagerSession) GetDepth(id *big.Int, tick *big.Int) (uint64, error) {
	return _CloberV2BookManager.Contract.GetDepth(&_CloberV2BookManager.CallOpts, id, tick)
}

// GetDepth is a free data retrieval call binding the contract method 0x41a8bb88.
//
// Solidity: function getDepth(uint192 id, int24 tick) view returns(uint64)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetDepth(id *big.Int, tick *big.Int) (uint64, error) {
	return _CloberV2BookManager.Contract.GetDepth(&_CloberV2BookManager.CallOpts, id, tick)
}

// GetHighest is a free data retrieval call binding the contract method 0xcdc92f2d.
//
// Solidity: function getHighest(uint192 id) view returns(int24)
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetHighest(opts *bind.CallOpts, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getHighest", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetHighest is a free data retrieval call binding the contract method 0xcdc92f2d.
//
// Solidity: function getHighest(uint192 id) view returns(int24)
func (_CloberV2BookManager *CloberV2BookManagerSession) GetHighest(id *big.Int) (*big.Int, error) {
	return _CloberV2BookManager.Contract.GetHighest(&_CloberV2BookManager.CallOpts, id)
}

// GetHighest is a free data retrieval call binding the contract method 0xcdc92f2d.
//
// Solidity: function getHighest(uint192 id) view returns(int24)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetHighest(id *big.Int) (*big.Int, error) {
	return _CloberV2BookManager.Contract.GetHighest(&_CloberV2BookManager.CallOpts, id)
}

// GetLock is a free data retrieval call binding the contract method 0xd68f4dd1.
//
// Solidity: function getLock(uint256 i) view returns(address, address)
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetLock(opts *bind.CallOpts, i *big.Int) (common.Address, common.Address, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getLock", i)

	if err != nil {
		return *new(common.Address), *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	out1 := *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return out0, out1, err

}

// GetLock is a free data retrieval call binding the contract method 0xd68f4dd1.
//
// Solidity: function getLock(uint256 i) view returns(address, address)
func (_CloberV2BookManager *CloberV2BookManagerSession) GetLock(i *big.Int) (common.Address, common.Address, error) {
	return _CloberV2BookManager.Contract.GetLock(&_CloberV2BookManager.CallOpts, i)
}

// GetLock is a free data retrieval call binding the contract method 0xd68f4dd1.
//
// Solidity: function getLock(uint256 i) view returns(address, address)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetLock(i *big.Int) (common.Address, common.Address, error) {
	return _CloberV2BookManager.Contract.GetLock(&_CloberV2BookManager.CallOpts, i)
}

// GetLockData is a free data retrieval call binding the contract method 0x4c02bf0b.
//
// Solidity: function getLockData() view returns(uint128, uint128)
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetLockData(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getLockData")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetLockData is a free data retrieval call binding the contract method 0x4c02bf0b.
//
// Solidity: function getLockData() view returns(uint128, uint128)
func (_CloberV2BookManager *CloberV2BookManagerSession) GetLockData() (*big.Int, *big.Int, error) {
	return _CloberV2BookManager.Contract.GetLockData(&_CloberV2BookManager.CallOpts)
}

// GetLockData is a free data retrieval call binding the contract method 0x4c02bf0b.
//
// Solidity: function getLockData() view returns(uint128, uint128)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetLockData() (*big.Int, *big.Int, error) {
	return _CloberV2BookManager.Contract.GetLockData(&_CloberV2BookManager.CallOpts)
}

// GetOrder is a free data retrieval call binding the contract method 0xd09ef241.
//
// Solidity: function getOrder(uint256 id) view returns((address,uint64,uint64))
func (_CloberV2BookManager *CloberV2BookManagerCaller) GetOrder(opts *bind.CallOpts, id *big.Int) (IBookManagerOrderInfo, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "getOrder", id)

	if err != nil {
		return *new(IBookManagerOrderInfo), err
	}

	out0 := *abi.ConvertType(out[0], new(IBookManagerOrderInfo)).(*IBookManagerOrderInfo)

	return out0, err

}

// GetOrder is a free data retrieval call binding the contract method 0xd09ef241.
//
// Solidity: function getOrder(uint256 id) view returns((address,uint64,uint64))
func (_CloberV2BookManager *CloberV2BookManagerSession) GetOrder(id *big.Int) (IBookManagerOrderInfo, error) {
	return _CloberV2BookManager.Contract.GetOrder(&_CloberV2BookManager.CallOpts, id)
}

// GetOrder is a free data retrieval call binding the contract method 0xd09ef241.
//
// Solidity: function getOrder(uint256 id) view returns((address,uint64,uint64))
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) GetOrder(id *big.Int) (IBookManagerOrderInfo, error) {
	return _CloberV2BookManager.Contract.GetOrder(&_CloberV2BookManager.CallOpts, id)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCaller) IsApprovedForAll(opts *bind.CallOpts, owner common.Address, operator common.Address) (bool, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "isApprovedForAll", owner, operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerSession) IsApprovedForAll(owner common.Address, operator common.Address) (bool, error) {
	return _CloberV2BookManager.Contract.IsApprovedForAll(&_CloberV2BookManager.CallOpts, owner, operator)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) IsApprovedForAll(owner common.Address, operator common.Address) (bool, error) {
	return _CloberV2BookManager.Contract.IsApprovedForAll(&_CloberV2BookManager.CallOpts, owner, operator)
}

// IsEmpty is a free data retrieval call binding the contract method 0xfcc8fc9b.
//
// Solidity: function isEmpty(uint192 id) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCaller) IsEmpty(opts *bind.CallOpts, id *big.Int) (bool, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "isEmpty", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsEmpty is a free data retrieval call binding the contract method 0xfcc8fc9b.
//
// Solidity: function isEmpty(uint192 id) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerSession) IsEmpty(id *big.Int) (bool, error) {
	return _CloberV2BookManager.Contract.IsEmpty(&_CloberV2BookManager.CallOpts, id)
}

// IsEmpty is a free data retrieval call binding the contract method 0xfcc8fc9b.
//
// Solidity: function isEmpty(uint192 id) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) IsEmpty(id *big.Int) (bool, error) {
	return _CloberV2BookManager.Contract.IsEmpty(&_CloberV2BookManager.CallOpts, id)
}

// IsOpened is a free data retrieval call binding the contract method 0x55af6a32.
//
// Solidity: function isOpened(uint192 id) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCaller) IsOpened(opts *bind.CallOpts, id *big.Int) (bool, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "isOpened", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsOpened is a free data retrieval call binding the contract method 0x55af6a32.
//
// Solidity: function isOpened(uint192 id) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerSession) IsOpened(id *big.Int) (bool, error) {
	return _CloberV2BookManager.Contract.IsOpened(&_CloberV2BookManager.CallOpts, id)
}

// IsOpened is a free data retrieval call binding the contract method 0x55af6a32.
//
// Solidity: function isOpened(uint192 id) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) IsOpened(id *big.Int) (bool, error) {
	return _CloberV2BookManager.Contract.IsOpened(&_CloberV2BookManager.CallOpts, id)
}

// IsWhitelisted is a free data retrieval call binding the contract method 0x3af32abf.
//
// Solidity: function isWhitelisted(address provider) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCaller) IsWhitelisted(opts *bind.CallOpts, provider common.Address) (bool, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "isWhitelisted", provider)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWhitelisted is a free data retrieval call binding the contract method 0x3af32abf.
//
// Solidity: function isWhitelisted(address provider) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerSession) IsWhitelisted(provider common.Address) (bool, error) {
	return _CloberV2BookManager.Contract.IsWhitelisted(&_CloberV2BookManager.CallOpts, provider)
}

// IsWhitelisted is a free data retrieval call binding the contract method 0x3af32abf.
//
// Solidity: function isWhitelisted(address provider) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) IsWhitelisted(provider common.Address) (bool, error) {
	return _CloberV2BookManager.Contract.IsWhitelisted(&_CloberV2BookManager.CallOpts, provider)
}

// Load is a free data retrieval call binding the contract method 0xf0350799.
//
// Solidity: function load(bytes32 slot) view returns(bytes32 value)
func (_CloberV2BookManager *CloberV2BookManagerCaller) Load(opts *bind.CallOpts, slot [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "load", slot)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Load is a free data retrieval call binding the contract method 0xf0350799.
//
// Solidity: function load(bytes32 slot) view returns(bytes32 value)
func (_CloberV2BookManager *CloberV2BookManagerSession) Load(slot [32]byte) ([32]byte, error) {
	return _CloberV2BookManager.Contract.Load(&_CloberV2BookManager.CallOpts, slot)
}

// Load is a free data retrieval call binding the contract method 0xf0350799.
//
// Solidity: function load(bytes32 slot) view returns(bytes32 value)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) Load(slot [32]byte) ([32]byte, error) {
	return _CloberV2BookManager.Contract.Load(&_CloberV2BookManager.CallOpts, slot)
}

// Load0 is a free data retrieval call binding the contract method 0xf86a11b3.
//
// Solidity: function load(bytes32 startSlot, uint256 nSlot) view returns(bytes value)
func (_CloberV2BookManager *CloberV2BookManagerCaller) Load0(opts *bind.CallOpts, startSlot [32]byte, nSlot *big.Int) ([]byte, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "load0", startSlot, nSlot)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// Load0 is a free data retrieval call binding the contract method 0xf86a11b3.
//
// Solidity: function load(bytes32 startSlot, uint256 nSlot) view returns(bytes value)
func (_CloberV2BookManager *CloberV2BookManagerSession) Load0(startSlot [32]byte, nSlot *big.Int) ([]byte, error) {
	return _CloberV2BookManager.Contract.Load0(&_CloberV2BookManager.CallOpts, startSlot, nSlot)
}

// Load0 is a free data retrieval call binding the contract method 0xf86a11b3.
//
// Solidity: function load(bytes32 startSlot, uint256 nSlot) view returns(bytes value)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) Load0(startSlot [32]byte, nSlot *big.Int) ([]byte, error) {
	return _CloberV2BookManager.Contract.Load0(&_CloberV2BookManager.CallOpts, startSlot, nSlot)
}

// MaxLessThan is a free data retrieval call binding the contract method 0xa179dadc.
//
// Solidity: function maxLessThan(uint192 id, int24 tick) view returns(int24)
func (_CloberV2BookManager *CloberV2BookManagerCaller) MaxLessThan(opts *bind.CallOpts, id *big.Int, tick *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "maxLessThan", id, tick)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxLessThan is a free data retrieval call binding the contract method 0xa179dadc.
//
// Solidity: function maxLessThan(uint192 id, int24 tick) view returns(int24)
func (_CloberV2BookManager *CloberV2BookManagerSession) MaxLessThan(id *big.Int, tick *big.Int) (*big.Int, error) {
	return _CloberV2BookManager.Contract.MaxLessThan(&_CloberV2BookManager.CallOpts, id, tick)
}

// MaxLessThan is a free data retrieval call binding the contract method 0xa179dadc.
//
// Solidity: function maxLessThan(uint192 id, int24 tick) view returns(int24)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) MaxLessThan(id *big.Int, tick *big.Int) (*big.Int, error) {
	return _CloberV2BookManager.Contract.MaxLessThan(&_CloberV2BookManager.CallOpts, id, tick)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerSession) Name() (string, error) {
	return _CloberV2BookManager.Contract.Name(&_CloberV2BookManager.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) Name() (string, error) {
	return _CloberV2BookManager.Contract.Name(&_CloberV2BookManager.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x141a468c.
//
// Solidity: function nonces(uint256 id) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerCaller) Nonces(opts *bind.CallOpts, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "nonces", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x141a468c.
//
// Solidity: function nonces(uint256 id) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerSession) Nonces(id *big.Int) (*big.Int, error) {
	return _CloberV2BookManager.Contract.Nonces(&_CloberV2BookManager.CallOpts, id)
}

// Nonces is a free data retrieval call binding the contract method 0x141a468c.
//
// Solidity: function nonces(uint256 id) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) Nonces(id *big.Int) (*big.Int, error) {
	return _CloberV2BookManager.Contract.Nonces(&_CloberV2BookManager.CallOpts, id)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerSession) Owner() (common.Address, error) {
	return _CloberV2BookManager.Contract.Owner(&_CloberV2BookManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) Owner() (common.Address, error) {
	return _CloberV2BookManager.Contract.Owner(&_CloberV2BookManager.CallOpts)
}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCaller) OwnerOf(opts *bind.CallOpts, tokenId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "ownerOf", tokenId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerSession) OwnerOf(tokenId *big.Int) (common.Address, error) {
	return _CloberV2BookManager.Contract.OwnerOf(&_CloberV2BookManager.CallOpts, tokenId)
}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) OwnerOf(tokenId *big.Int) (common.Address, error) {
	return _CloberV2BookManager.Contract.OwnerOf(&_CloberV2BookManager.CallOpts, tokenId)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerSession) PendingOwner() (common.Address, error) {
	return _CloberV2BookManager.Contract.PendingOwner(&_CloberV2BookManager.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) PendingOwner() (common.Address, error) {
	return _CloberV2BookManager.Contract.PendingOwner(&_CloberV2BookManager.CallOpts)
}

// ReservesOf is a free data retrieval call binding the contract method 0x93c85a21.
//
// Solidity: function reservesOf(address currency) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerCaller) ReservesOf(opts *bind.CallOpts, currency common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "reservesOf", currency)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReservesOf is a free data retrieval call binding the contract method 0x93c85a21.
//
// Solidity: function reservesOf(address currency) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerSession) ReservesOf(currency common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.ReservesOf(&_CloberV2BookManager.CallOpts, currency)
}

// ReservesOf is a free data retrieval call binding the contract method 0x93c85a21.
//
// Solidity: function reservesOf(address currency) view returns(uint256)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) ReservesOf(currency common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.ReservesOf(&_CloberV2BookManager.CallOpts, currency)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _CloberV2BookManager.Contract.SupportsInterface(&_CloberV2BookManager.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _CloberV2BookManager.Contract.SupportsInterface(&_CloberV2BookManager.CallOpts, interfaceId)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerSession) Symbol() (string, error) {
	return _CloberV2BookManager.Contract.Symbol(&_CloberV2BookManager.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) Symbol() (string, error) {
	return _CloberV2BookManager.Contract.Symbol(&_CloberV2BookManager.CallOpts)
}

// TokenOwed is a free data retrieval call binding the contract method 0x3e547b06.
//
// Solidity: function tokenOwed(address provider, address currency) view returns(uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerCaller) TokenOwed(opts *bind.CallOpts, provider common.Address, currency common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "tokenOwed", provider, currency)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenOwed is a free data retrieval call binding the contract method 0x3e547b06.
//
// Solidity: function tokenOwed(address provider, address currency) view returns(uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerSession) TokenOwed(provider common.Address, currency common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.TokenOwed(&_CloberV2BookManager.CallOpts, provider, currency)
}

// TokenOwed is a free data retrieval call binding the contract method 0x3e547b06.
//
// Solidity: function tokenOwed(address provider, address currency) view returns(uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) TokenOwed(provider common.Address, currency common.Address) (*big.Int, error) {
	return _CloberV2BookManager.Contract.TokenOwed(&_CloberV2BookManager.CallOpts, provider, currency)
}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 tokenId) view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCaller) TokenURI(opts *bind.CallOpts, tokenId *big.Int) (string, error) {
	var out []interface{}
	err := _CloberV2BookManager.contract.Call(opts, &out, "tokenURI", tokenId)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 tokenId) view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerSession) TokenURI(tokenId *big.Int) (string, error) {
	return _CloberV2BookManager.Contract.TokenURI(&_CloberV2BookManager.CallOpts, tokenId)
}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 tokenId) view returns(string)
func (_CloberV2BookManager *CloberV2BookManagerCallerSession) TokenURI(tokenId *big.Int) (string, error) {
	return _CloberV2BookManager.Contract.TokenURI(&_CloberV2BookManager.CallOpts, tokenId)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) AcceptOwnership() (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.AcceptOwnership(&_CloberV2BookManager.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.AcceptOwnership(&_CloberV2BookManager.TransactOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Approve(opts *bind.TransactOpts, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "approve", to, tokenId)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) Approve(to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Approve(&_CloberV2BookManager.TransactOpts, to, tokenId)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Approve(to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Approve(&_CloberV2BookManager.TransactOpts, to, tokenId)
}

// Cancel is a paid mutator transaction binding the contract method 0x14d6a9eb.
//
// Solidity: function cancel((uint256,uint64) params, bytes hookData) returns(uint256 canceledAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Cancel(opts *bind.TransactOpts, params IBookManagerCancelParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "cancel", params, hookData)
}

// Cancel is a paid mutator transaction binding the contract method 0x14d6a9eb.
//
// Solidity: function cancel((uint256,uint64) params, bytes hookData) returns(uint256 canceledAmount)
func (_CloberV2BookManager *CloberV2BookManagerSession) Cancel(params IBookManagerCancelParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Cancel(&_CloberV2BookManager.TransactOpts, params, hookData)
}

// Cancel is a paid mutator transaction binding the contract method 0x14d6a9eb.
//
// Solidity: function cancel((uint256,uint64) params, bytes hookData) returns(uint256 canceledAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Cancel(params IBookManagerCancelParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Cancel(&_CloberV2BookManager.TransactOpts, params, hookData)
}

// Claim is a paid mutator transaction binding the contract method 0x38926b6d.
//
// Solidity: function claim(uint256 id, bytes hookData) returns(uint256 claimedAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Claim(opts *bind.TransactOpts, id *big.Int, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "claim", id, hookData)
}

// Claim is a paid mutator transaction binding the contract method 0x38926b6d.
//
// Solidity: function claim(uint256 id, bytes hookData) returns(uint256 claimedAmount)
func (_CloberV2BookManager *CloberV2BookManagerSession) Claim(id *big.Int, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Claim(&_CloberV2BookManager.TransactOpts, id, hookData)
}

// Claim is a paid mutator transaction binding the contract method 0x38926b6d.
//
// Solidity: function claim(uint256 id, bytes hookData) returns(uint256 claimedAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Claim(id *big.Int, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Claim(&_CloberV2BookManager.TransactOpts, id, hookData)
}

// Collect is a paid mutator transaction binding the contract method 0xa12ef25e.
//
// Solidity: function collect(address recipient, address currency) returns(uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Collect(opts *bind.TransactOpts, recipient common.Address, currency common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "collect", recipient, currency)
}

// Collect is a paid mutator transaction binding the contract method 0xa12ef25e.
//
// Solidity: function collect(address recipient, address currency) returns(uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerSession) Collect(recipient common.Address, currency common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Collect(&_CloberV2BookManager.TransactOpts, recipient, currency)
}

// Collect is a paid mutator transaction binding the contract method 0xa12ef25e.
//
// Solidity: function collect(address recipient, address currency) returns(uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Collect(recipient common.Address, currency common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Collect(&_CloberV2BookManager.TransactOpts, recipient, currency)
}

// Delist is a paid mutator transaction binding the contract method 0x6b2cc75c.
//
// Solidity: function delist(address provider) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Delist(opts *bind.TransactOpts, provider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "delist", provider)
}

// Delist is a paid mutator transaction binding the contract method 0x6b2cc75c.
//
// Solidity: function delist(address provider) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) Delist(provider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Delist(&_CloberV2BookManager.TransactOpts, provider)
}

// Delist is a paid mutator transaction binding the contract method 0x6b2cc75c.
//
// Solidity: function delist(address provider) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Delist(provider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Delist(&_CloberV2BookManager.TransactOpts, provider)
}

// Lock is a paid mutator transaction binding the contract method 0x9ca17998.
//
// Solidity: function lock(address locker, bytes data) returns(bytes result)
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Lock(opts *bind.TransactOpts, locker common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "lock", locker, data)
}

// Lock is a paid mutator transaction binding the contract method 0x9ca17998.
//
// Solidity: function lock(address locker, bytes data) returns(bytes result)
func (_CloberV2BookManager *CloberV2BookManagerSession) Lock(locker common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Lock(&_CloberV2BookManager.TransactOpts, locker, data)
}

// Lock is a paid mutator transaction binding the contract method 0x9ca17998.
//
// Solidity: function lock(address locker, bytes data) returns(bytes result)
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Lock(locker common.Address, data []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Lock(&_CloberV2BookManager.TransactOpts, locker, data)
}

// Make is a paid mutator transaction binding the contract method 0x1dbef488.
//
// Solidity: function make(((address,uint64,address,uint24,address,uint24),int24,uint64,address) params, bytes hookData) returns(uint256 id, uint256 quoteAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Make(opts *bind.TransactOpts, params IBookManagerMakeParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "make", params, hookData)
}

// Make is a paid mutator transaction binding the contract method 0x1dbef488.
//
// Solidity: function make(((address,uint64,address,uint24,address,uint24),int24,uint64,address) params, bytes hookData) returns(uint256 id, uint256 quoteAmount)
func (_CloberV2BookManager *CloberV2BookManagerSession) Make(params IBookManagerMakeParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Make(&_CloberV2BookManager.TransactOpts, params, hookData)
}

// Make is a paid mutator transaction binding the contract method 0x1dbef488.
//
// Solidity: function make(((address,uint64,address,uint24,address,uint24),int24,uint64,address) params, bytes hookData) returns(uint256 id, uint256 quoteAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Make(params IBookManagerMakeParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Make(&_CloberV2BookManager.TransactOpts, params, hookData)
}

// Open is a paid mutator transaction binding the contract method 0xfefc7c51.
//
// Solidity: function open((address,uint64,address,uint24,address,uint24) key, bytes hookData) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Open(opts *bind.TransactOpts, key IBookManagerBookKey, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "open", key, hookData)
}

// Open is a paid mutator transaction binding the contract method 0xfefc7c51.
//
// Solidity: function open((address,uint64,address,uint24,address,uint24) key, bytes hookData) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) Open(key IBookManagerBookKey, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Open(&_CloberV2BookManager.TransactOpts, key, hookData)
}

// Open is a paid mutator transaction binding the contract method 0xfefc7c51.
//
// Solidity: function open((address,uint64,address,uint24,address,uint24) key, bytes hookData) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Open(key IBookManagerBookKey, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Open(&_CloberV2BookManager.TransactOpts, key, hookData)
}

// Permit is a paid mutator transaction binding the contract method 0x7ac2ff7b.
//
// Solidity: function permit(address spender, uint256 tokenId, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Permit(opts *bind.TransactOpts, spender common.Address, tokenId *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "permit", spender, tokenId, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0x7ac2ff7b.
//
// Solidity: function permit(address spender, uint256 tokenId, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) Permit(spender common.Address, tokenId *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Permit(&_CloberV2BookManager.TransactOpts, spender, tokenId, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0x7ac2ff7b.
//
// Solidity: function permit(address spender, uint256 tokenId, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Permit(spender common.Address, tokenId *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Permit(&_CloberV2BookManager.TransactOpts, spender, tokenId, deadline, v, r, s)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) RenounceOwnership() (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.RenounceOwnership(&_CloberV2BookManager.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.RenounceOwnership(&_CloberV2BookManager.TransactOpts)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) SafeTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "safeTransferFrom", from, to, tokenId)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) SafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SafeTransferFrom(&_CloberV2BookManager.TransactOpts, from, to, tokenId)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) SafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SafeTransferFrom(&_CloberV2BookManager.TransactOpts, from, to, tokenId)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) SafeTransferFrom0(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "safeTransferFrom0", from, to, tokenId, data)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) SafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SafeTransferFrom0(&_CloberV2BookManager.TransactOpts, from, to, tokenId, data)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) SafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SafeTransferFrom0(&_CloberV2BookManager.TransactOpts, from, to, tokenId, data)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) SetApprovalForAll(opts *bind.TransactOpts, operator common.Address, approved bool) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "setApprovalForAll", operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SetApprovalForAll(&_CloberV2BookManager.TransactOpts, operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SetApprovalForAll(&_CloberV2BookManager.TransactOpts, operator, approved)
}

// SetDefaultProvider is a paid mutator transaction binding the contract method 0xde4478ec.
//
// Solidity: function setDefaultProvider(address newDefaultProvider) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) SetDefaultProvider(opts *bind.TransactOpts, newDefaultProvider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "setDefaultProvider", newDefaultProvider)
}

// SetDefaultProvider is a paid mutator transaction binding the contract method 0xde4478ec.
//
// Solidity: function setDefaultProvider(address newDefaultProvider) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) SetDefaultProvider(newDefaultProvider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SetDefaultProvider(&_CloberV2BookManager.TransactOpts, newDefaultProvider)
}

// SetDefaultProvider is a paid mutator transaction binding the contract method 0xde4478ec.
//
// Solidity: function setDefaultProvider(address newDefaultProvider) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) SetDefaultProvider(newDefaultProvider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.SetDefaultProvider(&_CloberV2BookManager.TransactOpts, newDefaultProvider)
}

// Settle is a paid mutator transaction binding the contract method 0x6a256b29.
//
// Solidity: function settle(address currency) payable returns(uint256 paid)
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Settle(opts *bind.TransactOpts, currency common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "settle", currency)
}

// Settle is a paid mutator transaction binding the contract method 0x6a256b29.
//
// Solidity: function settle(address currency) payable returns(uint256 paid)
func (_CloberV2BookManager *CloberV2BookManagerSession) Settle(currency common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Settle(&_CloberV2BookManager.TransactOpts, currency)
}

// Settle is a paid mutator transaction binding the contract method 0x6a256b29.
//
// Solidity: function settle(address currency) payable returns(uint256 paid)
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Settle(currency common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Settle(&_CloberV2BookManager.TransactOpts, currency)
}

// Take is a paid mutator transaction binding the contract method 0x3b9500b0.
//
// Solidity: function take(((address,uint64,address,uint24,address,uint24),int24,uint64) params, bytes hookData) returns(uint256 quoteAmount, uint256 baseAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Take(opts *bind.TransactOpts, params IBookManagerTakeParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "take", params, hookData)
}

// Take is a paid mutator transaction binding the contract method 0x3b9500b0.
//
// Solidity: function take(((address,uint64,address,uint24,address,uint24),int24,uint64) params, bytes hookData) returns(uint256 quoteAmount, uint256 baseAmount)
func (_CloberV2BookManager *CloberV2BookManagerSession) Take(params IBookManagerTakeParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Take(&_CloberV2BookManager.TransactOpts, params, hookData)
}

// Take is a paid mutator transaction binding the contract method 0x3b9500b0.
//
// Solidity: function take(((address,uint64,address,uint24,address,uint24),int24,uint64) params, bytes hookData) returns(uint256 quoteAmount, uint256 baseAmount)
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Take(params IBookManagerTakeParams, hookData []byte) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Take(&_CloberV2BookManager.TransactOpts, params, hookData)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "transferFrom", from, to, tokenId)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) TransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.TransferFrom(&_CloberV2BookManager.TransactOpts, from, to, tokenId)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) TransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.TransferFrom(&_CloberV2BookManager.TransactOpts, from, to, tokenId)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.TransferOwnership(&_CloberV2BookManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.TransferOwnership(&_CloberV2BookManager.TransactOpts, newOwner)
}

// Whitelist is a paid mutator transaction binding the contract method 0x9b19251a.
//
// Solidity: function whitelist(address provider) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Whitelist(opts *bind.TransactOpts, provider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "whitelist", provider)
}

// Whitelist is a paid mutator transaction binding the contract method 0x9b19251a.
//
// Solidity: function whitelist(address provider) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) Whitelist(provider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Whitelist(&_CloberV2BookManager.TransactOpts, provider)
}

// Whitelist is a paid mutator transaction binding the contract method 0x9b19251a.
//
// Solidity: function whitelist(address provider) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Whitelist(provider common.Address) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Whitelist(&_CloberV2BookManager.TransactOpts, provider)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd9caed12.
//
// Solidity: function withdraw(address currency, address to, uint256 amount) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Withdraw(opts *bind.TransactOpts, currency common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.Transact(opts, "withdraw", currency, to, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd9caed12.
//
// Solidity: function withdraw(address currency, address to, uint256 amount) returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) Withdraw(currency common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Withdraw(&_CloberV2BookManager.TransactOpts, currency, to, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd9caed12.
//
// Solidity: function withdraw(address currency, address to, uint256 amount) returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Withdraw(currency common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Withdraw(&_CloberV2BookManager.TransactOpts, currency, to, amount)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CloberV2BookManager.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2BookManager *CloberV2BookManagerSession) Receive() (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Receive(&_CloberV2BookManager.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_CloberV2BookManager *CloberV2BookManagerTransactorSession) Receive() (*types.Transaction, error) {
	return _CloberV2BookManager.Contract.Receive(&_CloberV2BookManager.TransactOpts)
}

// CloberV2BookManagerApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the CloberV2BookManager contract.
type CloberV2BookManagerApprovalIterator struct {
	Event *CloberV2BookManagerApproval // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerApproval)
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
		it.Event = new(CloberV2BookManagerApproval)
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
func (it *CloberV2BookManagerApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerApproval represents a Approval event raised by the CloberV2BookManager contract.
type CloberV2BookManagerApproval struct {
	Owner    common.Address
	Approved common.Address
	TokenId  *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, approved []common.Address, tokenId []*big.Int) (*CloberV2BookManagerApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var approvedRule []interface{}
	for _, approvedItem := range approved {
		approvedRule = append(approvedRule, approvedItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Approval", ownerRule, approvedRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerApprovalIterator{contract: _CloberV2BookManager.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerApproval, owner []common.Address, approved []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var approvedRule []interface{}
	for _, approvedItem := range approved {
		approvedRule = append(approvedRule, approvedItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Approval", ownerRule, approvedRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerApproval)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseApproval(log types.Log) (*CloberV2BookManagerApproval, error) {
	event := new(CloberV2BookManagerApproval)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the CloberV2BookManager contract.
type CloberV2BookManagerApprovalForAllIterator struct {
	Event *CloberV2BookManagerApprovalForAll // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerApprovalForAll)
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
		it.Event = new(CloberV2BookManagerApprovalForAll)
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
func (it *CloberV2BookManagerApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerApprovalForAll represents a ApprovalForAll event raised by the CloberV2BookManager contract.
type CloberV2BookManagerApprovalForAll struct {
	Owner    common.Address
	Operator common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterApprovalForAll(opts *bind.FilterOpts, owner []common.Address, operator []common.Address) (*CloberV2BookManagerApprovalForAllIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "ApprovalForAll", ownerRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerApprovalForAllIterator{contract: _CloberV2BookManager.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerApprovalForAll, owner []common.Address, operator []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "ApprovalForAll", ownerRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerApprovalForAll)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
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

// ParseApprovalForAll is a log parse operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseApprovalForAll(log types.Log) (*CloberV2BookManagerApprovalForAll, error) {
	event := new(CloberV2BookManagerApprovalForAll)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerCancelIterator is returned from FilterCancel and is used to iterate over the raw logs and unpacked data for Cancel events raised by the CloberV2BookManager contract.
type CloberV2BookManagerCancelIterator struct {
	Event *CloberV2BookManagerCancel // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerCancelIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerCancel)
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
		it.Event = new(CloberV2BookManagerCancel)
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
func (it *CloberV2BookManagerCancelIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerCancelIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerCancel represents a Cancel event raised by the CloberV2BookManager contract.
type CloberV2BookManagerCancel struct {
	OrderId *big.Int
	Unit    uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterCancel is a free log retrieval operation binding the contract event 0x0c6ba7ef5064094c17cce013aa4c617a23e2582f867774d07a5931de43b85d72.
//
// Solidity: event Cancel(uint256 indexed orderId, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterCancel(opts *bind.FilterOpts, orderId []*big.Int) (*CloberV2BookManagerCancelIterator, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Cancel", orderIdRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerCancelIterator{contract: _CloberV2BookManager.contract, event: "Cancel", logs: logs, sub: sub}, nil
}

// WatchCancel is a free log subscription operation binding the contract event 0x0c6ba7ef5064094c17cce013aa4c617a23e2582f867774d07a5931de43b85d72.
//
// Solidity: event Cancel(uint256 indexed orderId, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchCancel(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerCancel, orderId []*big.Int) (event.Subscription, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Cancel", orderIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerCancel)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Cancel", log); err != nil {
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

// ParseCancel is a log parse operation binding the contract event 0x0c6ba7ef5064094c17cce013aa4c617a23e2582f867774d07a5931de43b85d72.
//
// Solidity: event Cancel(uint256 indexed orderId, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseCancel(log types.Log) (*CloberV2BookManagerCancel, error) {
	event := new(CloberV2BookManagerCancel)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Cancel", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerClaimIterator is returned from FilterClaim and is used to iterate over the raw logs and unpacked data for Claim events raised by the CloberV2BookManager contract.
type CloberV2BookManagerClaimIterator struct {
	Event *CloberV2BookManagerClaim // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerClaimIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerClaim)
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
		it.Event = new(CloberV2BookManagerClaim)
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
func (it *CloberV2BookManagerClaimIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerClaimIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerClaim represents a Claim event raised by the CloberV2BookManager contract.
type CloberV2BookManagerClaim struct {
	OrderId *big.Int
	Unit    uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterClaim is a free log retrieval operation binding the contract event 0xfc7df80a30ee916cc040221cf6fcfb3c6dc994b3fa4c4ab23e8a0f134de5c0c0.
//
// Solidity: event Claim(uint256 indexed orderId, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterClaim(opts *bind.FilterOpts, orderId []*big.Int) (*CloberV2BookManagerClaimIterator, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Claim", orderIdRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerClaimIterator{contract: _CloberV2BookManager.contract, event: "Claim", logs: logs, sub: sub}, nil
}

// WatchClaim is a free log subscription operation binding the contract event 0xfc7df80a30ee916cc040221cf6fcfb3c6dc994b3fa4c4ab23e8a0f134de5c0c0.
//
// Solidity: event Claim(uint256 indexed orderId, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchClaim(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerClaim, orderId []*big.Int) (event.Subscription, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Claim", orderIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerClaim)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Claim", log); err != nil {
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

// ParseClaim is a log parse operation binding the contract event 0xfc7df80a30ee916cc040221cf6fcfb3c6dc994b3fa4c4ab23e8a0f134de5c0c0.
//
// Solidity: event Claim(uint256 indexed orderId, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseClaim(log types.Log) (*CloberV2BookManagerClaim, error) {
	event := new(CloberV2BookManagerClaim)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Claim", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerCollectIterator is returned from FilterCollect and is used to iterate over the raw logs and unpacked data for Collect events raised by the CloberV2BookManager contract.
type CloberV2BookManagerCollectIterator struct {
	Event *CloberV2BookManagerCollect // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerCollectIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerCollect)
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
		it.Event = new(CloberV2BookManagerCollect)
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
func (it *CloberV2BookManagerCollectIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerCollectIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerCollect represents a Collect event raised by the CloberV2BookManager contract.
type CloberV2BookManagerCollect struct {
	Provider  common.Address
	Recipient common.Address
	Currency  common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCollect is a free log retrieval operation binding the contract event 0x1c4f94f28cc9152354d4b98b8614b28c6c828a98d88228fa9577c7b9475e120c.
//
// Solidity: event Collect(address indexed provider, address indexed recipient, address indexed currency, uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterCollect(opts *bind.FilterOpts, provider []common.Address, recipient []common.Address, currency []common.Address) (*CloberV2BookManagerCollectIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var currencyRule []interface{}
	for _, currencyItem := range currency {
		currencyRule = append(currencyRule, currencyItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Collect", providerRule, recipientRule, currencyRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerCollectIterator{contract: _CloberV2BookManager.contract, event: "Collect", logs: logs, sub: sub}, nil
}

// WatchCollect is a free log subscription operation binding the contract event 0x1c4f94f28cc9152354d4b98b8614b28c6c828a98d88228fa9577c7b9475e120c.
//
// Solidity: event Collect(address indexed provider, address indexed recipient, address indexed currency, uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchCollect(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerCollect, provider []common.Address, recipient []common.Address, currency []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var currencyRule []interface{}
	for _, currencyItem := range currency {
		currencyRule = append(currencyRule, currencyItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Collect", providerRule, recipientRule, currencyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerCollect)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Collect", log); err != nil {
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

// ParseCollect is a log parse operation binding the contract event 0x1c4f94f28cc9152354d4b98b8614b28c6c828a98d88228fa9577c7b9475e120c.
//
// Solidity: event Collect(address indexed provider, address indexed recipient, address indexed currency, uint256 amount)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseCollect(log types.Log) (*CloberV2BookManagerCollect, error) {
	event := new(CloberV2BookManagerCollect)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Collect", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerDelistIterator is returned from FilterDelist and is used to iterate over the raw logs and unpacked data for Delist events raised by the CloberV2BookManager contract.
type CloberV2BookManagerDelistIterator struct {
	Event *CloberV2BookManagerDelist // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerDelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerDelist)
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
		it.Event = new(CloberV2BookManagerDelist)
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
func (it *CloberV2BookManagerDelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerDelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerDelist represents a Delist event raised by the CloberV2BookManager contract.
type CloberV2BookManagerDelist struct {
	Provider common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterDelist is a free log retrieval operation binding the contract event 0x88f58aa68e1f754fecfec41a6758d18d4a53fa15d4e206fd54bbdfe7a9e98da7.
//
// Solidity: event Delist(address indexed provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterDelist(opts *bind.FilterOpts, provider []common.Address) (*CloberV2BookManagerDelistIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Delist", providerRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerDelistIterator{contract: _CloberV2BookManager.contract, event: "Delist", logs: logs, sub: sub}, nil
}

// WatchDelist is a free log subscription operation binding the contract event 0x88f58aa68e1f754fecfec41a6758d18d4a53fa15d4e206fd54bbdfe7a9e98da7.
//
// Solidity: event Delist(address indexed provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchDelist(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerDelist, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Delist", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerDelist)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Delist", log); err != nil {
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

// ParseDelist is a log parse operation binding the contract event 0x88f58aa68e1f754fecfec41a6758d18d4a53fa15d4e206fd54bbdfe7a9e98da7.
//
// Solidity: event Delist(address indexed provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseDelist(log types.Log) (*CloberV2BookManagerDelist, error) {
	event := new(CloberV2BookManagerDelist)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Delist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the CloberV2BookManager contract.
type CloberV2BookManagerEIP712DomainChangedIterator struct {
	Event *CloberV2BookManagerEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerEIP712DomainChanged)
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
		it.Event = new(CloberV2BookManagerEIP712DomainChanged)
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
func (it *CloberV2BookManagerEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerEIP712DomainChanged represents a EIP712DomainChanged event raised by the CloberV2BookManager contract.
type CloberV2BookManagerEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*CloberV2BookManagerEIP712DomainChangedIterator, error) {

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerEIP712DomainChangedIterator{contract: _CloberV2BookManager.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerEIP712DomainChanged)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseEIP712DomainChanged(log types.Log) (*CloberV2BookManagerEIP712DomainChanged, error) {
	event := new(CloberV2BookManagerEIP712DomainChanged)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerMakeIterator is returned from FilterMake and is used to iterate over the raw logs and unpacked data for Make events raised by the CloberV2BookManager contract.
type CloberV2BookManagerMakeIterator struct {
	Event *CloberV2BookManagerMake // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerMakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerMake)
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
		it.Event = new(CloberV2BookManagerMake)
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
func (it *CloberV2BookManagerMakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerMakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerMake represents a Make event raised by the CloberV2BookManager contract.
type CloberV2BookManagerMake struct {
	BookId     *big.Int
	User       common.Address
	Tick       *big.Int
	OrderIndex *big.Int
	Unit       uint64
	Provider   common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMake is a free log retrieval operation binding the contract event 0x251db4df45fa692f68b4e3f072919384c5b71995c71bf22888385168930fd22a.
//
// Solidity: event Make(uint192 indexed bookId, address indexed user, int24 tick, uint256 orderIndex, uint64 unit, address provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterMake(opts *bind.FilterOpts, bookId []*big.Int, user []common.Address) (*CloberV2BookManagerMakeIterator, error) {

	var bookIdRule []interface{}
	for _, bookIdItem := range bookId {
		bookIdRule = append(bookIdRule, bookIdItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Make", bookIdRule, userRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerMakeIterator{contract: _CloberV2BookManager.contract, event: "Make", logs: logs, sub: sub}, nil
}

// WatchMake is a free log subscription operation binding the contract event 0x251db4df45fa692f68b4e3f072919384c5b71995c71bf22888385168930fd22a.
//
// Solidity: event Make(uint192 indexed bookId, address indexed user, int24 tick, uint256 orderIndex, uint64 unit, address provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchMake(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerMake, bookId []*big.Int, user []common.Address) (event.Subscription, error) {

	var bookIdRule []interface{}
	for _, bookIdItem := range bookId {
		bookIdRule = append(bookIdRule, bookIdItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Make", bookIdRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerMake)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Make", log); err != nil {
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

// ParseMake is a log parse operation binding the contract event 0x251db4df45fa692f68b4e3f072919384c5b71995c71bf22888385168930fd22a.
//
// Solidity: event Make(uint192 indexed bookId, address indexed user, int24 tick, uint256 orderIndex, uint64 unit, address provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseMake(log types.Log) (*CloberV2BookManagerMake, error) {
	event := new(CloberV2BookManagerMake)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Make", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerOpenIterator is returned from FilterOpen and is used to iterate over the raw logs and unpacked data for Open events raised by the CloberV2BookManager contract.
type CloberV2BookManagerOpenIterator struct {
	Event *CloberV2BookManagerOpen // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerOpenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerOpen)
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
		it.Event = new(CloberV2BookManagerOpen)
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
func (it *CloberV2BookManagerOpenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerOpenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerOpen represents a Open event raised by the CloberV2BookManager contract.
type CloberV2BookManagerOpen struct {
	Id          *big.Int
	Base        common.Address
	Quote       common.Address
	UnitSize    uint64
	MakerPolicy *big.Int
	TakerPolicy *big.Int
	Hooks       common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterOpen is a free log retrieval operation binding the contract event 0x803427d75ce3214f82dc7aa4910635170a6655e2c1663dc03429dd04100cba5a.
//
// Solidity: event Open(uint192 indexed id, address indexed base, address indexed quote, uint64 unitSize, uint24 makerPolicy, uint24 takerPolicy, address hooks)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterOpen(opts *bind.FilterOpts, id []*big.Int, base []common.Address, quote []common.Address) (*CloberV2BookManagerOpenIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var baseRule []interface{}
	for _, baseItem := range base {
		baseRule = append(baseRule, baseItem)
	}
	var quoteRule []interface{}
	for _, quoteItem := range quote {
		quoteRule = append(quoteRule, quoteItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Open", idRule, baseRule, quoteRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerOpenIterator{contract: _CloberV2BookManager.contract, event: "Open", logs: logs, sub: sub}, nil
}

// WatchOpen is a free log subscription operation binding the contract event 0x803427d75ce3214f82dc7aa4910635170a6655e2c1663dc03429dd04100cba5a.
//
// Solidity: event Open(uint192 indexed id, address indexed base, address indexed quote, uint64 unitSize, uint24 makerPolicy, uint24 takerPolicy, address hooks)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchOpen(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerOpen, id []*big.Int, base []common.Address, quote []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var baseRule []interface{}
	for _, baseItem := range base {
		baseRule = append(baseRule, baseItem)
	}
	var quoteRule []interface{}
	for _, quoteItem := range quote {
		quoteRule = append(quoteRule, quoteItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Open", idRule, baseRule, quoteRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerOpen)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Open", log); err != nil {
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

// ParseOpen is a log parse operation binding the contract event 0x803427d75ce3214f82dc7aa4910635170a6655e2c1663dc03429dd04100cba5a.
//
// Solidity: event Open(uint192 indexed id, address indexed base, address indexed quote, uint64 unitSize, uint24 makerPolicy, uint24 takerPolicy, address hooks)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseOpen(log types.Log) (*CloberV2BookManagerOpen, error) {
	event := new(CloberV2BookManagerOpen)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Open", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the CloberV2BookManager contract.
type CloberV2BookManagerOwnershipTransferStartedIterator struct {
	Event *CloberV2BookManagerOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerOwnershipTransferStarted)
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
		it.Event = new(CloberV2BookManagerOwnershipTransferStarted)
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
func (it *CloberV2BookManagerOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the CloberV2BookManager contract.
type CloberV2BookManagerOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*CloberV2BookManagerOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerOwnershipTransferStartedIterator{contract: _CloberV2BookManager.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerOwnershipTransferStarted)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseOwnershipTransferStarted(log types.Log) (*CloberV2BookManagerOwnershipTransferStarted, error) {
	event := new(CloberV2BookManagerOwnershipTransferStarted)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the CloberV2BookManager contract.
type CloberV2BookManagerOwnershipTransferredIterator struct {
	Event *CloberV2BookManagerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerOwnershipTransferred)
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
		it.Event = new(CloberV2BookManagerOwnershipTransferred)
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
func (it *CloberV2BookManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerOwnershipTransferred represents a OwnershipTransferred event raised by the CloberV2BookManager contract.
type CloberV2BookManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*CloberV2BookManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerOwnershipTransferredIterator{contract: _CloberV2BookManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerOwnershipTransferred)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseOwnershipTransferred(log types.Log) (*CloberV2BookManagerOwnershipTransferred, error) {
	event := new(CloberV2BookManagerOwnershipTransferred)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerSetDefaultProviderIterator is returned from FilterSetDefaultProvider and is used to iterate over the raw logs and unpacked data for SetDefaultProvider events raised by the CloberV2BookManager contract.
type CloberV2BookManagerSetDefaultProviderIterator struct {
	Event *CloberV2BookManagerSetDefaultProvider // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerSetDefaultProviderIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerSetDefaultProvider)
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
		it.Event = new(CloberV2BookManagerSetDefaultProvider)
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
func (it *CloberV2BookManagerSetDefaultProviderIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerSetDefaultProviderIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerSetDefaultProvider represents a SetDefaultProvider event raised by the CloberV2BookManager contract.
type CloberV2BookManagerSetDefaultProvider struct {
	NewDefaultProvider common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterSetDefaultProvider is a free log retrieval operation binding the contract event 0xef673bbfc2ac7e4d4b810bffda0b15a1f2b48c2aa4d178d3fca87d0d1f337062.
//
// Solidity: event SetDefaultProvider(address indexed newDefaultProvider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterSetDefaultProvider(opts *bind.FilterOpts, newDefaultProvider []common.Address) (*CloberV2BookManagerSetDefaultProviderIterator, error) {

	var newDefaultProviderRule []interface{}
	for _, newDefaultProviderItem := range newDefaultProvider {
		newDefaultProviderRule = append(newDefaultProviderRule, newDefaultProviderItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "SetDefaultProvider", newDefaultProviderRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerSetDefaultProviderIterator{contract: _CloberV2BookManager.contract, event: "SetDefaultProvider", logs: logs, sub: sub}, nil
}

// WatchSetDefaultProvider is a free log subscription operation binding the contract event 0xef673bbfc2ac7e4d4b810bffda0b15a1f2b48c2aa4d178d3fca87d0d1f337062.
//
// Solidity: event SetDefaultProvider(address indexed newDefaultProvider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchSetDefaultProvider(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerSetDefaultProvider, newDefaultProvider []common.Address) (event.Subscription, error) {

	var newDefaultProviderRule []interface{}
	for _, newDefaultProviderItem := range newDefaultProvider {
		newDefaultProviderRule = append(newDefaultProviderRule, newDefaultProviderItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "SetDefaultProvider", newDefaultProviderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerSetDefaultProvider)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "SetDefaultProvider", log); err != nil {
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

// ParseSetDefaultProvider is a log parse operation binding the contract event 0xef673bbfc2ac7e4d4b810bffda0b15a1f2b48c2aa4d178d3fca87d0d1f337062.
//
// Solidity: event SetDefaultProvider(address indexed newDefaultProvider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseSetDefaultProvider(log types.Log) (*CloberV2BookManagerSetDefaultProvider, error) {
	event := new(CloberV2BookManagerSetDefaultProvider)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "SetDefaultProvider", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerTakeIterator is returned from FilterTake and is used to iterate over the raw logs and unpacked data for Take events raised by the CloberV2BookManager contract.
type CloberV2BookManagerTakeIterator struct {
	Event *CloberV2BookManagerTake // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerTakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerTake)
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
		it.Event = new(CloberV2BookManagerTake)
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
func (it *CloberV2BookManagerTakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerTakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerTake represents a Take event raised by the CloberV2BookManager contract.
type CloberV2BookManagerTake struct {
	BookId *big.Int
	User   common.Address
	Tick   *big.Int
	Unit   uint64
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTake is a free log retrieval operation binding the contract event 0xc4c20b9c4a5ada3b01b7a391a08dd81a1be01dd8ef63170dd9da44ecee3db11b.
//
// Solidity: event Take(uint192 indexed bookId, address indexed user, int24 tick, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterTake(opts *bind.FilterOpts, bookId []*big.Int, user []common.Address) (*CloberV2BookManagerTakeIterator, error) {

	var bookIdRule []interface{}
	for _, bookIdItem := range bookId {
		bookIdRule = append(bookIdRule, bookIdItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Take", bookIdRule, userRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerTakeIterator{contract: _CloberV2BookManager.contract, event: "Take", logs: logs, sub: sub}, nil
}

// WatchTake is a free log subscription operation binding the contract event 0xc4c20b9c4a5ada3b01b7a391a08dd81a1be01dd8ef63170dd9da44ecee3db11b.
//
// Solidity: event Take(uint192 indexed bookId, address indexed user, int24 tick, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchTake(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerTake, bookId []*big.Int, user []common.Address) (event.Subscription, error) {

	var bookIdRule []interface{}
	for _, bookIdItem := range bookId {
		bookIdRule = append(bookIdRule, bookIdItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Take", bookIdRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerTake)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Take", log); err != nil {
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

// ParseTake is a log parse operation binding the contract event 0xc4c20b9c4a5ada3b01b7a391a08dd81a1be01dd8ef63170dd9da44ecee3db11b.
//
// Solidity: event Take(uint192 indexed bookId, address indexed user, int24 tick, uint64 unit)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseTake(log types.Log) (*CloberV2BookManagerTake, error) {
	event := new(CloberV2BookManagerTake)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Take", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the CloberV2BookManager contract.
type CloberV2BookManagerTransferIterator struct {
	Event *CloberV2BookManagerTransfer // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerTransfer)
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
		it.Event = new(CloberV2BookManagerTransfer)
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
func (it *CloberV2BookManagerTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerTransfer represents a Transfer event raised by the CloberV2BookManager contract.
type CloberV2BookManagerTransfer struct {
	From    common.Address
	To      common.Address
	TokenId *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address, tokenId []*big.Int) (*CloberV2BookManagerTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Transfer", fromRule, toRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerTransferIterator{contract: _CloberV2BookManager.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerTransfer, from []common.Address, to []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Transfer", fromRule, toRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerTransfer)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Transfer", log); err != nil {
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
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseTransfer(log types.Log) (*CloberV2BookManagerTransfer, error) {
	event := new(CloberV2BookManagerTransfer)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CloberV2BookManagerWhitelistIterator is returned from FilterWhitelist and is used to iterate over the raw logs and unpacked data for Whitelist events raised by the CloberV2BookManager contract.
type CloberV2BookManagerWhitelistIterator struct {
	Event *CloberV2BookManagerWhitelist // Event containing the contract specifics and raw log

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
func (it *CloberV2BookManagerWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CloberV2BookManagerWhitelist)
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
		it.Event = new(CloberV2BookManagerWhitelist)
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
func (it *CloberV2BookManagerWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CloberV2BookManagerWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CloberV2BookManagerWhitelist represents a Whitelist event raised by the CloberV2BookManager contract.
type CloberV2BookManagerWhitelist struct {
	Provider common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWhitelist is a free log retrieval operation binding the contract event 0xeb73900b98b6a3e2b8b01708fe544760cf570d21e7fbe5225f24e48b5b2b432e.
//
// Solidity: event Whitelist(address indexed provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) FilterWhitelist(opts *bind.FilterOpts, provider []common.Address) (*CloberV2BookManagerWhitelistIterator, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.FilterLogs(opts, "Whitelist", providerRule)
	if err != nil {
		return nil, err
	}
	return &CloberV2BookManagerWhitelistIterator{contract: _CloberV2BookManager.contract, event: "Whitelist", logs: logs, sub: sub}, nil
}

// WatchWhitelist is a free log subscription operation binding the contract event 0xeb73900b98b6a3e2b8b01708fe544760cf570d21e7fbe5225f24e48b5b2b432e.
//
// Solidity: event Whitelist(address indexed provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) WatchWhitelist(opts *bind.WatchOpts, sink chan<- *CloberV2BookManagerWhitelist, provider []common.Address) (event.Subscription, error) {

	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _CloberV2BookManager.contract.WatchLogs(opts, "Whitelist", providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CloberV2BookManagerWhitelist)
				if err := _CloberV2BookManager.contract.UnpackLog(event, "Whitelist", log); err != nil {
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

// ParseWhitelist is a log parse operation binding the contract event 0xeb73900b98b6a3e2b8b01708fe544760cf570d21e7fbe5225f24e48b5b2b432e.
//
// Solidity: event Whitelist(address indexed provider)
func (_CloberV2BookManager *CloberV2BookManagerFilterer) ParseWhitelist(log types.Log) (*CloberV2BookManagerWhitelist, error) {
	event := new(CloberV2BookManagerWhitelist)
	if err := _CloberV2BookManager.contract.UnpackLog(event, "Whitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
