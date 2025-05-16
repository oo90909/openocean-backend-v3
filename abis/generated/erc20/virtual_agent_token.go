// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package erc20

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

// VirtualAgentTokenMetaData contains all meta data concerning the VirtualAgentToken contract.
var VirtualAgentTokenMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AdapterParamsMustBeEmpty\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AdditionToPoolIsBelowPerTransactionMinimum\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AdditionToPoolWouldExceedPerAddressCap\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AdditionToPoolWouldExceedPoolCap\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AddressAlreadySet\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AllowanceDecreasedBelowZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AlreadyInitialised\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ApprovalCallerNotOwnerNorApproved\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ApprovalQueryForNonexistentToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ApproveFromTheZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ApproveToTheZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AuctionStatusIsNotEnded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AuctionStatusIsNotOpen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"modules\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"txGas\",\"type\":\"uint256\"}],\"name\":\"AuxCallFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BalanceMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BalanceQueryForZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BidMustBeBelowTheFloorForRefundDuringAuction\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BidMustBeBelowTheFloorWhenReducingQuantity\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumIErrors.BondingCurveErrorType\",\"name\":\"error\",\"type\":\"uint8\"}],\"name\":\"BondingCurveError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BurnExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BurnFromTheZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotAdminNorFactory\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotDepositBoxOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotFactory\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotFactoryOrProjectOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotFactoryProjectOwnerOrPool\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"CallerIsNotPlatformAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"CallerIsNotSuperAdmin\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotTheManager\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerIsNotTheOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CallerMustBeLzApp\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CanOnlyReduce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotAddLiquidityOnCreateAndUseDRIPool\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotSetNewManagerToTheZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotSetNewOwnerToTheZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotSetToZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotWithdrawThisToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CollectionAlreadyRevealed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ContractIsDecommissioned\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ContractIsNotPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ContractIsPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DecreasedAllowanceBelowZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DeployerOnly\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DeploymentError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DepositBoxIsNotOpen\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DestinationIsNotTrustedSource\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DriPoolAddressCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"GasLimitIsTooLow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IncorrectConfirmationValue\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IncorrectPayment\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InitialLiquidityAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InitialLiquidityNotYetAdded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAdapterParams\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidEndpointCaller\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMinGas\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOracleSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPayload\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSourceSendingContract\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTotalShares\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LPLockUpMustFitUint88\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LimitsCanOnlyBeRaised\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidityPoolCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidityPoolMustBeAContractAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ListLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MachineAddressCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ManagerUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxBidQuantityIs255\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"requested\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"alreadyMinted\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAllowance\",\"type\":\"uint256\"}],\"name\":\"MaxPublicMintAllowanceExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxSupplyTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxTokensPerTxnExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxTokensPerWalletExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MetadataIsLocked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MinGasLimitNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MintERC2309QuantityExceedsLimit\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MintToZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MintZeroQuantity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MintingIsClosedForever\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NewBuyTaxBasisPointsExceedsMaximum\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NewSellTaxBasisPointsExceedsMaximum\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoETHForLiquidityPair\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoPaymentDue\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoRefundForCaller\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoStoredMessage\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoTokenForLiquidityPair\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoTrustedPathRecord\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NothingToClaim\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OperationDidNotSucceed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OracleSignatureHasExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OwnerQueryForNonexistentToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OwnershipNotInitializedForExtraData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParamTooLargeEndDate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParamTooLargeMinETH\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParamTooLargePerAddressMax\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParamTooLargePoolPerTxnMinETH\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParamTooLargePoolSupply\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParamTooLargeStartDate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParamTooLargeVestingDays\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ParametersDoNotMatchSignedMessage\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PassedConfigDoesNotMatchApproved\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PauseCutOffHasPassed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PaymentMustCoverPerMintFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PermitDidNotSucceed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PlatformAdminCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PlatformTreasuryCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolIsAboveMinimum\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolIsBelowMinimum\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolPhaseIsClosed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolPhaseIsNotAfter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolVestingNotYetComplete\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProjectOwnerCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProofInvalid\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"QuantityExceedsMaxPossibleCollectionSupply\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"QuantityExceedsRemainingCollectionSupply\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"QuantityExceedsRemainingPhaseSupply\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReferralIdAlreadyUsed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RequestingMoreThanAvailableBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"previouslyMinted\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requested\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"remainingAllocation\",\"type\":\"uint256\"}],\"name\":\"RequestingMoreThanRemainingAllocation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RoyaltyFeeWillExceedSalePrice\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ShareTotalCannotBeZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SliceOutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SliceOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SuperAdminCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SupplyTotalMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SupportWindowIsNotOpen\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TaxFreeAddressCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TaxPeriodStillInForce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TemplateCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TemplateNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ThisMintIsClosed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TotalSharesMustMatchDenominator\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferAmountExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferCallerNotOwnerNorApproved\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferFromIncorrectOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferFromZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferToNonERC721ReceiverImplementer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferToZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"URIQueryForNonexistentToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnrecognisedVRFMode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VRFCoordinatorCannotBeAddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ValueExceedsMaximum\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldThreshold\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newThreshold\",\"type\":\"uint256\"}],\"name\":\"AutoSwapThresholdUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"identifier\",\"type\":\"uint256\"}],\"name\":\"ExternalCallError\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenA\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenB\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpToken\",\"type\":\"uint256\"}],\"name\":\"InitialLiquidityAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldMaxTokensPerTransaction\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newMaxTokensPerTransaction\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldMaxTokensPerWallet\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newMaxTokensPerWallet\",\"type\":\"uint256\"}],\"name\":\"LimitsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"addedPool\",\"type\":\"address\"}],\"name\":\"LiquidityPoolAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"addedPool\",\"type\":\"address\"}],\"name\":\"LiquidityPoolCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"removedPool\",\"type\":\"address\"}],\"name\":\"LiquidityPoolRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldBuyBasisPoints\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newBuyBasisPoints\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldSellBasisPoints\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newSellBasisPoints\",\"type\":\"uint256\"}],\"name\":\"ProjectTaxBasisPointsChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"treasury\",\"type\":\"address\"}],\"name\":\"ProjectTaxRecipientUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"RevenueAutoSwap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"addedValidCaller\",\"type\":\"bytes32\"}],\"name\":\"ValidCallerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"removedValidCaller\",\"type\":\"bytes32\"}],\"name\":\"ValidCallerRemoved\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"lpOwner\",\"type\":\"address\"}],\"name\":\"addInitialLiquidity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newLiquidityPool_\",\"type\":\"address\"}],\"name\":\"addLiquidityPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"newValidCallerHash_\",\"type\":\"bytes32\"}],\"name\":\"addValidCaller\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"botProtectionDurationInSeconds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"burnFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"distributeTaxTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fundedDate\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[3]\",\"name\":\"integrationAddresses_\",\"type\":\"address[3]\"},{\"internalType\":\"bytes\",\"name\":\"baseParams_\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"supplyParams_\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"taxParams_\",\"type\":\"bytes\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"queryAddress_\",\"type\":\"address\"}],\"name\":\"isLiquidityPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"queryHash_\",\"type\":\"bytes32\"}],\"name\":\"isValidCaller\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"liquidityPools\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"liquidityPools_\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pairToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"projectBuyTaxBasisPoints\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"projectSellTaxBasisPoints\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"projectTaxPendingSwap\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"projectTaxRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"removedLiquidityPool_\",\"type\":\"address\"}],\"name\":\"removeLiquidityPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"removedValidCallerHash_\",\"type\":\"bytes32\"}],\"name\":\"removeValidCaller\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"newProjectBuyTaxBasisPoints_\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"newProjectSellTaxBasisPoints_\",\"type\":\"uint16\"}],\"name\":\"setProjectTaxRates\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"projectTaxRecipient_\",\"type\":\"address\"}],\"name\":\"setProjectTaxRecipient\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"swapThresholdBasisPoints_\",\"type\":\"uint16\"}],\"name\":\"setSwapThresholdBasisPoints\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapThresholdBasisPoints\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalBuyTaxBasisPoints\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSellTaxBasisPoints\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"uniswapV2Pair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validCallers\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"validCallerHashes_\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"}],\"name\":\"withdrawERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"}],\"name\":\"withdrawETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// VirtualAgentTokenABI is the input ABI used to generate the binding from.
// Deprecated: Use VirtualAgentTokenMetaData.ABI instead.
var VirtualAgentTokenABI = VirtualAgentTokenMetaData.ABI

// VirtualAgentToken is an auto generated Go binding around an Ethereum contract.
type VirtualAgentToken struct {
	VirtualAgentTokenCaller     // Read-only binding to the contract
	VirtualAgentTokenTransactor // Write-only binding to the contract
	VirtualAgentTokenFilterer   // Log filterer for contract events
}

// VirtualAgentTokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type VirtualAgentTokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualAgentTokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VirtualAgentTokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualAgentTokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VirtualAgentTokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VirtualAgentTokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VirtualAgentTokenSession struct {
	Contract     *VirtualAgentToken // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// VirtualAgentTokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VirtualAgentTokenCallerSession struct {
	Contract *VirtualAgentTokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// VirtualAgentTokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VirtualAgentTokenTransactorSession struct {
	Contract     *VirtualAgentTokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// VirtualAgentTokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type VirtualAgentTokenRaw struct {
	Contract *VirtualAgentToken // Generic contract binding to access the raw methods on
}

// VirtualAgentTokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VirtualAgentTokenCallerRaw struct {
	Contract *VirtualAgentTokenCaller // Generic read-only contract binding to access the raw methods on
}

// VirtualAgentTokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VirtualAgentTokenTransactorRaw struct {
	Contract *VirtualAgentTokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVirtualAgentToken creates a new instance of VirtualAgentToken, bound to a specific deployed contract.
func NewVirtualAgentToken(address common.Address, backend bind.ContractBackend) (*VirtualAgentToken, error) {
	contract, err := bindVirtualAgentToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentToken{VirtualAgentTokenCaller: VirtualAgentTokenCaller{contract: contract}, VirtualAgentTokenTransactor: VirtualAgentTokenTransactor{contract: contract}, VirtualAgentTokenFilterer: VirtualAgentTokenFilterer{contract: contract}}, nil
}

// NewVirtualAgentTokenCaller creates a new read-only instance of VirtualAgentToken, bound to a specific deployed contract.
func NewVirtualAgentTokenCaller(address common.Address, caller bind.ContractCaller) (*VirtualAgentTokenCaller, error) {
	contract, err := bindVirtualAgentToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenCaller{contract: contract}, nil
}

// NewVirtualAgentTokenTransactor creates a new write-only instance of VirtualAgentToken, bound to a specific deployed contract.
func NewVirtualAgentTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*VirtualAgentTokenTransactor, error) {
	contract, err := bindVirtualAgentToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenTransactor{contract: contract}, nil
}

// NewVirtualAgentTokenFilterer creates a new log filterer instance of VirtualAgentToken, bound to a specific deployed contract.
func NewVirtualAgentTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*VirtualAgentTokenFilterer, error) {
	contract, err := bindVirtualAgentToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenFilterer{contract: contract}, nil
}

// bindVirtualAgentToken binds a generic wrapper to an already deployed contract.
func bindVirtualAgentToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VirtualAgentTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualAgentToken *VirtualAgentTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualAgentToken.Contract.VirtualAgentTokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualAgentToken *VirtualAgentTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.VirtualAgentTokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualAgentToken *VirtualAgentTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.VirtualAgentTokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VirtualAgentToken *VirtualAgentTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VirtualAgentToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VirtualAgentToken *VirtualAgentTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VirtualAgentToken *VirtualAgentTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _VirtualAgentToken.Contract.Allowance(&_VirtualAgentToken.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _VirtualAgentToken.Contract.Allowance(&_VirtualAgentToken.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _VirtualAgentToken.Contract.BalanceOf(&_VirtualAgentToken.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _VirtualAgentToken.Contract.BalanceOf(&_VirtualAgentToken.CallOpts, account)
}

// BotProtectionDurationInSeconds is a free data retrieval call binding the contract method 0x63a9c1f2.
//
// Solidity: function botProtectionDurationInSeconds() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCaller) BotProtectionDurationInSeconds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "botProtectionDurationInSeconds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BotProtectionDurationInSeconds is a free data retrieval call binding the contract method 0x63a9c1f2.
//
// Solidity: function botProtectionDurationInSeconds() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenSession) BotProtectionDurationInSeconds() (*big.Int, error) {
	return _VirtualAgentToken.Contract.BotProtectionDurationInSeconds(&_VirtualAgentToken.CallOpts)
}

// BotProtectionDurationInSeconds is a free data retrieval call binding the contract method 0x63a9c1f2.
//
// Solidity: function botProtectionDurationInSeconds() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) BotProtectionDurationInSeconds() (*big.Int, error) {
	return _VirtualAgentToken.Contract.BotProtectionDurationInSeconds(&_VirtualAgentToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VirtualAgentToken *VirtualAgentTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VirtualAgentToken *VirtualAgentTokenSession) Decimals() (uint8, error) {
	return _VirtualAgentToken.Contract.Decimals(&_VirtualAgentToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) Decimals() (uint8, error) {
	return _VirtualAgentToken.Contract.Decimals(&_VirtualAgentToken.CallOpts)
}

// FundedDate is a free data retrieval call binding the contract method 0x10b828c9.
//
// Solidity: function fundedDate() view returns(uint32)
func (_VirtualAgentToken *VirtualAgentTokenCaller) FundedDate(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "fundedDate")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// FundedDate is a free data retrieval call binding the contract method 0x10b828c9.
//
// Solidity: function fundedDate() view returns(uint32)
func (_VirtualAgentToken *VirtualAgentTokenSession) FundedDate() (uint32, error) {
	return _VirtualAgentToken.Contract.FundedDate(&_VirtualAgentToken.CallOpts)
}

// FundedDate is a free data retrieval call binding the contract method 0x10b828c9.
//
// Solidity: function fundedDate() view returns(uint32)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) FundedDate() (uint32, error) {
	return _VirtualAgentToken.Contract.FundedDate(&_VirtualAgentToken.CallOpts)
}

// IsLiquidityPool is a free data retrieval call binding the contract method 0xe85455d7.
//
// Solidity: function isLiquidityPool(address queryAddress_) view returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenCaller) IsLiquidityPool(opts *bind.CallOpts, queryAddress_ common.Address) (bool, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "isLiquidityPool", queryAddress_)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsLiquidityPool is a free data retrieval call binding the contract method 0xe85455d7.
//
// Solidity: function isLiquidityPool(address queryAddress_) view returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenSession) IsLiquidityPool(queryAddress_ common.Address) (bool, error) {
	return _VirtualAgentToken.Contract.IsLiquidityPool(&_VirtualAgentToken.CallOpts, queryAddress_)
}

// IsLiquidityPool is a free data retrieval call binding the contract method 0xe85455d7.
//
// Solidity: function isLiquidityPool(address queryAddress_) view returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) IsLiquidityPool(queryAddress_ common.Address) (bool, error) {
	return _VirtualAgentToken.Contract.IsLiquidityPool(&_VirtualAgentToken.CallOpts, queryAddress_)
}

// IsValidCaller is a free data retrieval call binding the contract method 0xbfe3098f.
//
// Solidity: function isValidCaller(bytes32 queryHash_) view returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenCaller) IsValidCaller(opts *bind.CallOpts, queryHash_ [32]byte) (bool, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "isValidCaller", queryHash_)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsValidCaller is a free data retrieval call binding the contract method 0xbfe3098f.
//
// Solidity: function isValidCaller(bytes32 queryHash_) view returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenSession) IsValidCaller(queryHash_ [32]byte) (bool, error) {
	return _VirtualAgentToken.Contract.IsValidCaller(&_VirtualAgentToken.CallOpts, queryHash_)
}

// IsValidCaller is a free data retrieval call binding the contract method 0xbfe3098f.
//
// Solidity: function isValidCaller(bytes32 queryHash_) view returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) IsValidCaller(queryHash_ [32]byte) (bool, error) {
	return _VirtualAgentToken.Contract.IsValidCaller(&_VirtualAgentToken.CallOpts, queryHash_)
}

// LiquidityPools is a free data retrieval call binding the contract method 0xd6efd7c3.
//
// Solidity: function liquidityPools() view returns(address[] liquidityPools_)
func (_VirtualAgentToken *VirtualAgentTokenCaller) LiquidityPools(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "liquidityPools")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// LiquidityPools is a free data retrieval call binding the contract method 0xd6efd7c3.
//
// Solidity: function liquidityPools() view returns(address[] liquidityPools_)
func (_VirtualAgentToken *VirtualAgentTokenSession) LiquidityPools() ([]common.Address, error) {
	return _VirtualAgentToken.Contract.LiquidityPools(&_VirtualAgentToken.CallOpts)
}

// LiquidityPools is a free data retrieval call binding the contract method 0xd6efd7c3.
//
// Solidity: function liquidityPools() view returns(address[] liquidityPools_)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) LiquidityPools() ([]common.Address, error) {
	return _VirtualAgentToken.Contract.LiquidityPools(&_VirtualAgentToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VirtualAgentToken *VirtualAgentTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VirtualAgentToken *VirtualAgentTokenSession) Name() (string, error) {
	return _VirtualAgentToken.Contract.Name(&_VirtualAgentToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) Name() (string, error) {
	return _VirtualAgentToken.Contract.Name(&_VirtualAgentToken.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenSession) Owner() (common.Address, error) {
	return _VirtualAgentToken.Contract.Owner(&_VirtualAgentToken.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) Owner() (common.Address, error) {
	return _VirtualAgentToken.Contract.Owner(&_VirtualAgentToken.CallOpts)
}

// PairToken is a free data retrieval call binding the contract method 0x3de35b79.
//
// Solidity: function pairToken() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCaller) PairToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "pairToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PairToken is a free data retrieval call binding the contract method 0x3de35b79.
//
// Solidity: function pairToken() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenSession) PairToken() (common.Address, error) {
	return _VirtualAgentToken.Contract.PairToken(&_VirtualAgentToken.CallOpts)
}

// PairToken is a free data retrieval call binding the contract method 0x3de35b79.
//
// Solidity: function pairToken() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) PairToken() (common.Address, error) {
	return _VirtualAgentToken.Contract.PairToken(&_VirtualAgentToken.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenSession) PendingOwner() (common.Address, error) {
	return _VirtualAgentToken.Contract.PendingOwner(&_VirtualAgentToken.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) PendingOwner() (common.Address, error) {
	return _VirtualAgentToken.Contract.PendingOwner(&_VirtualAgentToken.CallOpts)
}

// ProjectBuyTaxBasisPoints is a free data retrieval call binding the contract method 0xa45cae02.
//
// Solidity: function projectBuyTaxBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenCaller) ProjectBuyTaxBasisPoints(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "projectBuyTaxBasisPoints")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// ProjectBuyTaxBasisPoints is a free data retrieval call binding the contract method 0xa45cae02.
//
// Solidity: function projectBuyTaxBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenSession) ProjectBuyTaxBasisPoints() (uint16, error) {
	return _VirtualAgentToken.Contract.ProjectBuyTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// ProjectBuyTaxBasisPoints is a free data retrieval call binding the contract method 0xa45cae02.
//
// Solidity: function projectBuyTaxBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) ProjectBuyTaxBasisPoints() (uint16, error) {
	return _VirtualAgentToken.Contract.ProjectBuyTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// ProjectSellTaxBasisPoints is a free data retrieval call binding the contract method 0xb2c5c9eb.
//
// Solidity: function projectSellTaxBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenCaller) ProjectSellTaxBasisPoints(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "projectSellTaxBasisPoints")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// ProjectSellTaxBasisPoints is a free data retrieval call binding the contract method 0xb2c5c9eb.
//
// Solidity: function projectSellTaxBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenSession) ProjectSellTaxBasisPoints() (uint16, error) {
	return _VirtualAgentToken.Contract.ProjectSellTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// ProjectSellTaxBasisPoints is a free data retrieval call binding the contract method 0xb2c5c9eb.
//
// Solidity: function projectSellTaxBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) ProjectSellTaxBasisPoints() (uint16, error) {
	return _VirtualAgentToken.Contract.ProjectSellTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// ProjectTaxPendingSwap is a free data retrieval call binding the contract method 0xb0d75097.
//
// Solidity: function projectTaxPendingSwap() view returns(uint128)
func (_VirtualAgentToken *VirtualAgentTokenCaller) ProjectTaxPendingSwap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "projectTaxPendingSwap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProjectTaxPendingSwap is a free data retrieval call binding the contract method 0xb0d75097.
//
// Solidity: function projectTaxPendingSwap() view returns(uint128)
func (_VirtualAgentToken *VirtualAgentTokenSession) ProjectTaxPendingSwap() (*big.Int, error) {
	return _VirtualAgentToken.Contract.ProjectTaxPendingSwap(&_VirtualAgentToken.CallOpts)
}

// ProjectTaxPendingSwap is a free data retrieval call binding the contract method 0xb0d75097.
//
// Solidity: function projectTaxPendingSwap() view returns(uint128)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) ProjectTaxPendingSwap() (*big.Int, error) {
	return _VirtualAgentToken.Contract.ProjectTaxPendingSwap(&_VirtualAgentToken.CallOpts)
}

// ProjectTaxRecipient is a free data retrieval call binding the contract method 0xea8b2424.
//
// Solidity: function projectTaxRecipient() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCaller) ProjectTaxRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "projectTaxRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProjectTaxRecipient is a free data retrieval call binding the contract method 0xea8b2424.
//
// Solidity: function projectTaxRecipient() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenSession) ProjectTaxRecipient() (common.Address, error) {
	return _VirtualAgentToken.Contract.ProjectTaxRecipient(&_VirtualAgentToken.CallOpts)
}

// ProjectTaxRecipient is a free data retrieval call binding the contract method 0xea8b2424.
//
// Solidity: function projectTaxRecipient() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) ProjectTaxRecipient() (common.Address, error) {
	return _VirtualAgentToken.Contract.ProjectTaxRecipient(&_VirtualAgentToken.CallOpts)
}

// SwapThresholdBasisPoints is a free data retrieval call binding the contract method 0x4bed5ad2.
//
// Solidity: function swapThresholdBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenCaller) SwapThresholdBasisPoints(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "swapThresholdBasisPoints")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// SwapThresholdBasisPoints is a free data retrieval call binding the contract method 0x4bed5ad2.
//
// Solidity: function swapThresholdBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenSession) SwapThresholdBasisPoints() (uint16, error) {
	return _VirtualAgentToken.Contract.SwapThresholdBasisPoints(&_VirtualAgentToken.CallOpts)
}

// SwapThresholdBasisPoints is a free data retrieval call binding the contract method 0x4bed5ad2.
//
// Solidity: function swapThresholdBasisPoints() view returns(uint16)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) SwapThresholdBasisPoints() (uint16, error) {
	return _VirtualAgentToken.Contract.SwapThresholdBasisPoints(&_VirtualAgentToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VirtualAgentToken *VirtualAgentTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VirtualAgentToken *VirtualAgentTokenSession) Symbol() (string, error) {
	return _VirtualAgentToken.Contract.Symbol(&_VirtualAgentToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) Symbol() (string, error) {
	return _VirtualAgentToken.Contract.Symbol(&_VirtualAgentToken.CallOpts)
}

// TotalBuyTaxBasisPoints is a free data retrieval call binding the contract method 0xeeae0f97.
//
// Solidity: function totalBuyTaxBasisPoints() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCaller) TotalBuyTaxBasisPoints(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "totalBuyTaxBasisPoints")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalBuyTaxBasisPoints is a free data retrieval call binding the contract method 0xeeae0f97.
//
// Solidity: function totalBuyTaxBasisPoints() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenSession) TotalBuyTaxBasisPoints() (*big.Int, error) {
	return _VirtualAgentToken.Contract.TotalBuyTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// TotalBuyTaxBasisPoints is a free data retrieval call binding the contract method 0xeeae0f97.
//
// Solidity: function totalBuyTaxBasisPoints() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) TotalBuyTaxBasisPoints() (*big.Int, error) {
	return _VirtualAgentToken.Contract.TotalBuyTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// TotalSellTaxBasisPoints is a free data retrieval call binding the contract method 0x038272b6.
//
// Solidity: function totalSellTaxBasisPoints() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCaller) TotalSellTaxBasisPoints(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "totalSellTaxBasisPoints")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSellTaxBasisPoints is a free data retrieval call binding the contract method 0x038272b6.
//
// Solidity: function totalSellTaxBasisPoints() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenSession) TotalSellTaxBasisPoints() (*big.Int, error) {
	return _VirtualAgentToken.Contract.TotalSellTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// TotalSellTaxBasisPoints is a free data retrieval call binding the contract method 0x038272b6.
//
// Solidity: function totalSellTaxBasisPoints() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) TotalSellTaxBasisPoints() (*big.Int, error) {
	return _VirtualAgentToken.Contract.TotalSellTaxBasisPoints(&_VirtualAgentToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenSession) TotalSupply() (*big.Int, error) {
	return _VirtualAgentToken.Contract.TotalSupply(&_VirtualAgentToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _VirtualAgentToken.Contract.TotalSupply(&_VirtualAgentToken.CallOpts)
}

// UniswapV2Pair is a free data retrieval call binding the contract method 0x49bd5a5e.
//
// Solidity: function uniswapV2Pair() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCaller) UniswapV2Pair(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "uniswapV2Pair")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UniswapV2Pair is a free data retrieval call binding the contract method 0x49bd5a5e.
//
// Solidity: function uniswapV2Pair() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenSession) UniswapV2Pair() (common.Address, error) {
	return _VirtualAgentToken.Contract.UniswapV2Pair(&_VirtualAgentToken.CallOpts)
}

// UniswapV2Pair is a free data retrieval call binding the contract method 0x49bd5a5e.
//
// Solidity: function uniswapV2Pair() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) UniswapV2Pair() (common.Address, error) {
	return _VirtualAgentToken.Contract.UniswapV2Pair(&_VirtualAgentToken.CallOpts)
}

// ValidCallers is a free data retrieval call binding the contract method 0xb498d39f.
//
// Solidity: function validCallers() view returns(bytes32[] validCallerHashes_)
func (_VirtualAgentToken *VirtualAgentTokenCaller) ValidCallers(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "validCallers")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// ValidCallers is a free data retrieval call binding the contract method 0xb498d39f.
//
// Solidity: function validCallers() view returns(bytes32[] validCallerHashes_)
func (_VirtualAgentToken *VirtualAgentTokenSession) ValidCallers() ([][32]byte, error) {
	return _VirtualAgentToken.Contract.ValidCallers(&_VirtualAgentToken.CallOpts)
}

// ValidCallers is a free data retrieval call binding the contract method 0xb498d39f.
//
// Solidity: function validCallers() view returns(bytes32[] validCallerHashes_)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) ValidCallers() ([][32]byte, error) {
	return _VirtualAgentToken.Contract.ValidCallers(&_VirtualAgentToken.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VirtualAgentToken.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenSession) Vault() (common.Address, error) {
	return _VirtualAgentToken.Contract.Vault(&_VirtualAgentToken.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_VirtualAgentToken *VirtualAgentTokenCallerSession) Vault() (common.Address, error) {
	return _VirtualAgentToken.Contract.Vault(&_VirtualAgentToken.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) AcceptOwnership() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AcceptOwnership(&_VirtualAgentToken.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AcceptOwnership(&_VirtualAgentToken.TransactOpts)
}

// AddInitialLiquidity is a paid mutator transaction binding the contract method 0x59cabbe4.
//
// Solidity: function addInitialLiquidity(address lpOwner) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) AddInitialLiquidity(opts *bind.TransactOpts, lpOwner common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "addInitialLiquidity", lpOwner)
}

// AddInitialLiquidity is a paid mutator transaction binding the contract method 0x59cabbe4.
//
// Solidity: function addInitialLiquidity(address lpOwner) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) AddInitialLiquidity(lpOwner common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AddInitialLiquidity(&_VirtualAgentToken.TransactOpts, lpOwner)
}

// AddInitialLiquidity is a paid mutator transaction binding the contract method 0x59cabbe4.
//
// Solidity: function addInitialLiquidity(address lpOwner) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) AddInitialLiquidity(lpOwner common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AddInitialLiquidity(&_VirtualAgentToken.TransactOpts, lpOwner)
}

// AddLiquidityPool is a paid mutator transaction binding the contract method 0xee6a934c.
//
// Solidity: function addLiquidityPool(address newLiquidityPool_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) AddLiquidityPool(opts *bind.TransactOpts, newLiquidityPool_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "addLiquidityPool", newLiquidityPool_)
}

// AddLiquidityPool is a paid mutator transaction binding the contract method 0xee6a934c.
//
// Solidity: function addLiquidityPool(address newLiquidityPool_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) AddLiquidityPool(newLiquidityPool_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AddLiquidityPool(&_VirtualAgentToken.TransactOpts, newLiquidityPool_)
}

// AddLiquidityPool is a paid mutator transaction binding the contract method 0xee6a934c.
//
// Solidity: function addLiquidityPool(address newLiquidityPool_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) AddLiquidityPool(newLiquidityPool_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AddLiquidityPool(&_VirtualAgentToken.TransactOpts, newLiquidityPool_)
}

// AddValidCaller is a paid mutator transaction binding the contract method 0xe37d9e95.
//
// Solidity: function addValidCaller(bytes32 newValidCallerHash_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) AddValidCaller(opts *bind.TransactOpts, newValidCallerHash_ [32]byte) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "addValidCaller", newValidCallerHash_)
}

// AddValidCaller is a paid mutator transaction binding the contract method 0xe37d9e95.
//
// Solidity: function addValidCaller(bytes32 newValidCallerHash_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) AddValidCaller(newValidCallerHash_ [32]byte) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AddValidCaller(&_VirtualAgentToken.TransactOpts, newValidCallerHash_)
}

// AddValidCaller is a paid mutator transaction binding the contract method 0xe37d9e95.
//
// Solidity: function addValidCaller(bytes32 newValidCallerHash_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) AddValidCaller(newValidCallerHash_ [32]byte) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.AddValidCaller(&_VirtualAgentToken.TransactOpts, newValidCallerHash_)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Approve(&_VirtualAgentToken.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Approve(&_VirtualAgentToken.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 value) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) Burn(opts *bind.TransactOpts, value *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "burn", value)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 value) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) Burn(value *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Burn(&_VirtualAgentToken.TransactOpts, value)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 value) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) Burn(value *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Burn(&_VirtualAgentToken.TransactOpts, value)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address account, uint256 value) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) BurnFrom(opts *bind.TransactOpts, account common.Address, value *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "burnFrom", account, value)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address account, uint256 value) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) BurnFrom(account common.Address, value *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.BurnFrom(&_VirtualAgentToken.TransactOpts, account, value)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address account, uint256 value) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) BurnFrom(account common.Address, value *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.BurnFrom(&_VirtualAgentToken.TransactOpts, account, value)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.DecreaseAllowance(&_VirtualAgentToken.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.DecreaseAllowance(&_VirtualAgentToken.TransactOpts, spender, subtractedValue)
}

// DistributeTaxTokens is a paid mutator transaction binding the contract method 0x2ead0955.
//
// Solidity: function distributeTaxTokens() returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) DistributeTaxTokens(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "distributeTaxTokens")
}

// DistributeTaxTokens is a paid mutator transaction binding the contract method 0x2ead0955.
//
// Solidity: function distributeTaxTokens() returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) DistributeTaxTokens() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.DistributeTaxTokens(&_VirtualAgentToken.TransactOpts)
}

// DistributeTaxTokens is a paid mutator transaction binding the contract method 0x2ead0955.
//
// Solidity: function distributeTaxTokens() returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) DistributeTaxTokens() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.DistributeTaxTokens(&_VirtualAgentToken.TransactOpts)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.IncreaseAllowance(&_VirtualAgentToken.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.IncreaseAllowance(&_VirtualAgentToken.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x84b1df52.
//
// Solidity: function initialize(address[3] integrationAddresses_, bytes baseParams_, bytes supplyParams_, bytes taxParams_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) Initialize(opts *bind.TransactOpts, integrationAddresses_ [3]common.Address, baseParams_ []byte, supplyParams_ []byte, taxParams_ []byte) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "initialize", integrationAddresses_, baseParams_, supplyParams_, taxParams_)
}

// Initialize is a paid mutator transaction binding the contract method 0x84b1df52.
//
// Solidity: function initialize(address[3] integrationAddresses_, bytes baseParams_, bytes supplyParams_, bytes taxParams_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) Initialize(integrationAddresses_ [3]common.Address, baseParams_ []byte, supplyParams_ []byte, taxParams_ []byte) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Initialize(&_VirtualAgentToken.TransactOpts, integrationAddresses_, baseParams_, supplyParams_, taxParams_)
}

// Initialize is a paid mutator transaction binding the contract method 0x84b1df52.
//
// Solidity: function initialize(address[3] integrationAddresses_, bytes baseParams_, bytes supplyParams_, bytes taxParams_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) Initialize(integrationAddresses_ [3]common.Address, baseParams_ []byte, supplyParams_ []byte, taxParams_ []byte) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Initialize(&_VirtualAgentToken.TransactOpts, integrationAddresses_, baseParams_, supplyParams_, taxParams_)
}

// RemoveLiquidityPool is a paid mutator transaction binding the contract method 0xae22107f.
//
// Solidity: function removeLiquidityPool(address removedLiquidityPool_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) RemoveLiquidityPool(opts *bind.TransactOpts, removedLiquidityPool_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "removeLiquidityPool", removedLiquidityPool_)
}

// RemoveLiquidityPool is a paid mutator transaction binding the contract method 0xae22107f.
//
// Solidity: function removeLiquidityPool(address removedLiquidityPool_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) RemoveLiquidityPool(removedLiquidityPool_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.RemoveLiquidityPool(&_VirtualAgentToken.TransactOpts, removedLiquidityPool_)
}

// RemoveLiquidityPool is a paid mutator transaction binding the contract method 0xae22107f.
//
// Solidity: function removeLiquidityPool(address removedLiquidityPool_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) RemoveLiquidityPool(removedLiquidityPool_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.RemoveLiquidityPool(&_VirtualAgentToken.TransactOpts, removedLiquidityPool_)
}

// RemoveValidCaller is a paid mutator transaction binding the contract method 0x8589287a.
//
// Solidity: function removeValidCaller(bytes32 removedValidCallerHash_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) RemoveValidCaller(opts *bind.TransactOpts, removedValidCallerHash_ [32]byte) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "removeValidCaller", removedValidCallerHash_)
}

// RemoveValidCaller is a paid mutator transaction binding the contract method 0x8589287a.
//
// Solidity: function removeValidCaller(bytes32 removedValidCallerHash_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) RemoveValidCaller(removedValidCallerHash_ [32]byte) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.RemoveValidCaller(&_VirtualAgentToken.TransactOpts, removedValidCallerHash_)
}

// RemoveValidCaller is a paid mutator transaction binding the contract method 0x8589287a.
//
// Solidity: function removeValidCaller(bytes32 removedValidCallerHash_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) RemoveValidCaller(removedValidCallerHash_ [32]byte) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.RemoveValidCaller(&_VirtualAgentToken.TransactOpts, removedValidCallerHash_)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) RenounceOwnership() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.RenounceOwnership(&_VirtualAgentToken.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.RenounceOwnership(&_VirtualAgentToken.TransactOpts)
}

// SetProjectTaxRates is a paid mutator transaction binding the contract method 0x936b2934.
//
// Solidity: function setProjectTaxRates(uint16 newProjectBuyTaxBasisPoints_, uint16 newProjectSellTaxBasisPoints_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) SetProjectTaxRates(opts *bind.TransactOpts, newProjectBuyTaxBasisPoints_ uint16, newProjectSellTaxBasisPoints_ uint16) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "setProjectTaxRates", newProjectBuyTaxBasisPoints_, newProjectSellTaxBasisPoints_)
}

// SetProjectTaxRates is a paid mutator transaction binding the contract method 0x936b2934.
//
// Solidity: function setProjectTaxRates(uint16 newProjectBuyTaxBasisPoints_, uint16 newProjectSellTaxBasisPoints_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) SetProjectTaxRates(newProjectBuyTaxBasisPoints_ uint16, newProjectSellTaxBasisPoints_ uint16) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.SetProjectTaxRates(&_VirtualAgentToken.TransactOpts, newProjectBuyTaxBasisPoints_, newProjectSellTaxBasisPoints_)
}

// SetProjectTaxRates is a paid mutator transaction binding the contract method 0x936b2934.
//
// Solidity: function setProjectTaxRates(uint16 newProjectBuyTaxBasisPoints_, uint16 newProjectSellTaxBasisPoints_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) SetProjectTaxRates(newProjectBuyTaxBasisPoints_ uint16, newProjectSellTaxBasisPoints_ uint16) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.SetProjectTaxRates(&_VirtualAgentToken.TransactOpts, newProjectBuyTaxBasisPoints_, newProjectSellTaxBasisPoints_)
}

// SetProjectTaxRecipient is a paid mutator transaction binding the contract method 0x9808751d.
//
// Solidity: function setProjectTaxRecipient(address projectTaxRecipient_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) SetProjectTaxRecipient(opts *bind.TransactOpts, projectTaxRecipient_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "setProjectTaxRecipient", projectTaxRecipient_)
}

// SetProjectTaxRecipient is a paid mutator transaction binding the contract method 0x9808751d.
//
// Solidity: function setProjectTaxRecipient(address projectTaxRecipient_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) SetProjectTaxRecipient(projectTaxRecipient_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.SetProjectTaxRecipient(&_VirtualAgentToken.TransactOpts, projectTaxRecipient_)
}

// SetProjectTaxRecipient is a paid mutator transaction binding the contract method 0x9808751d.
//
// Solidity: function setProjectTaxRecipient(address projectTaxRecipient_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) SetProjectTaxRecipient(projectTaxRecipient_ common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.SetProjectTaxRecipient(&_VirtualAgentToken.TransactOpts, projectTaxRecipient_)
}

// SetSwapThresholdBasisPoints is a paid mutator transaction binding the contract method 0x326b3b8b.
//
// Solidity: function setSwapThresholdBasisPoints(uint16 swapThresholdBasisPoints_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) SetSwapThresholdBasisPoints(opts *bind.TransactOpts, swapThresholdBasisPoints_ uint16) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "setSwapThresholdBasisPoints", swapThresholdBasisPoints_)
}

// SetSwapThresholdBasisPoints is a paid mutator transaction binding the contract method 0x326b3b8b.
//
// Solidity: function setSwapThresholdBasisPoints(uint16 swapThresholdBasisPoints_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) SetSwapThresholdBasisPoints(swapThresholdBasisPoints_ uint16) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.SetSwapThresholdBasisPoints(&_VirtualAgentToken.TransactOpts, swapThresholdBasisPoints_)
}

// SetSwapThresholdBasisPoints is a paid mutator transaction binding the contract method 0x326b3b8b.
//
// Solidity: function setSwapThresholdBasisPoints(uint16 swapThresholdBasisPoints_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) SetSwapThresholdBasisPoints(swapThresholdBasisPoints_ uint16) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.SetSwapThresholdBasisPoints(&_VirtualAgentToken.TransactOpts, swapThresholdBasisPoints_)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Transfer(&_VirtualAgentToken.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Transfer(&_VirtualAgentToken.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.TransferFrom(&_VirtualAgentToken.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.TransferFrom(&_VirtualAgentToken.TransactOpts, from, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.TransferOwnership(&_VirtualAgentToken.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.TransferOwnership(&_VirtualAgentToken.TransactOpts, newOwner)
}

// WithdrawERC20 is a paid mutator transaction binding the contract method 0xa1db9782.
//
// Solidity: function withdrawERC20(address token_, uint256 amount_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) WithdrawERC20(opts *bind.TransactOpts, token_ common.Address, amount_ *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "withdrawERC20", token_, amount_)
}

// WithdrawERC20 is a paid mutator transaction binding the contract method 0xa1db9782.
//
// Solidity: function withdrawERC20(address token_, uint256 amount_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) WithdrawERC20(token_ common.Address, amount_ *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.WithdrawERC20(&_VirtualAgentToken.TransactOpts, token_, amount_)
}

// WithdrawERC20 is a paid mutator transaction binding the contract method 0xa1db9782.
//
// Solidity: function withdrawERC20(address token_, uint256 amount_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) WithdrawERC20(token_ common.Address, amount_ *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.WithdrawERC20(&_VirtualAgentToken.TransactOpts, token_, amount_)
}

// WithdrawETH is a paid mutator transaction binding the contract method 0xf14210a6.
//
// Solidity: function withdrawETH(uint256 amount_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) WithdrawETH(opts *bind.TransactOpts, amount_ *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.Transact(opts, "withdrawETH", amount_)
}

// WithdrawETH is a paid mutator transaction binding the contract method 0xf14210a6.
//
// Solidity: function withdrawETH(uint256 amount_) returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) WithdrawETH(amount_ *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.WithdrawETH(&_VirtualAgentToken.TransactOpts, amount_)
}

// WithdrawETH is a paid mutator transaction binding the contract method 0xf14210a6.
//
// Solidity: function withdrawETH(uint256 amount_) returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) WithdrawETH(amount_ *big.Int) (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.WithdrawETH(&_VirtualAgentToken.TransactOpts, amount_)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VirtualAgentToken.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_VirtualAgentToken *VirtualAgentTokenSession) Receive() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Receive(&_VirtualAgentToken.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_VirtualAgentToken *VirtualAgentTokenTransactorSession) Receive() (*types.Transaction, error) {
	return _VirtualAgentToken.Contract.Receive(&_VirtualAgentToken.TransactOpts)
}

// VirtualAgentTokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the VirtualAgentToken contract.
type VirtualAgentTokenApprovalIterator struct {
	Event *VirtualAgentTokenApproval // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenApproval)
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
		it.Event = new(VirtualAgentTokenApproval)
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
func (it *VirtualAgentTokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenApproval represents a Approval event raised by the VirtualAgentToken contract.
type VirtualAgentTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*VirtualAgentTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenApprovalIterator{contract: _VirtualAgentToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenApproval)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseApproval(log types.Log) (*VirtualAgentTokenApproval, error) {
	event := new(VirtualAgentTokenApproval)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenAutoSwapThresholdUpdatedIterator is returned from FilterAutoSwapThresholdUpdated and is used to iterate over the raw logs and unpacked data for AutoSwapThresholdUpdated events raised by the VirtualAgentToken contract.
type VirtualAgentTokenAutoSwapThresholdUpdatedIterator struct {
	Event *VirtualAgentTokenAutoSwapThresholdUpdated // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenAutoSwapThresholdUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenAutoSwapThresholdUpdated)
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
		it.Event = new(VirtualAgentTokenAutoSwapThresholdUpdated)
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
func (it *VirtualAgentTokenAutoSwapThresholdUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenAutoSwapThresholdUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenAutoSwapThresholdUpdated represents a AutoSwapThresholdUpdated event raised by the VirtualAgentToken contract.
type VirtualAgentTokenAutoSwapThresholdUpdated struct {
	OldThreshold *big.Int
	NewThreshold *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAutoSwapThresholdUpdated is a free log retrieval operation binding the contract event 0xe4351c45b53ffb7ebad0b66cc0f1a3dfe2963c099421eeaded141104df39206a.
//
// Solidity: event AutoSwapThresholdUpdated(uint256 oldThreshold, uint256 newThreshold)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterAutoSwapThresholdUpdated(opts *bind.FilterOpts) (*VirtualAgentTokenAutoSwapThresholdUpdatedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "AutoSwapThresholdUpdated")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenAutoSwapThresholdUpdatedIterator{contract: _VirtualAgentToken.contract, event: "AutoSwapThresholdUpdated", logs: logs, sub: sub}, nil
}

// WatchAutoSwapThresholdUpdated is a free log subscription operation binding the contract event 0xe4351c45b53ffb7ebad0b66cc0f1a3dfe2963c099421eeaded141104df39206a.
//
// Solidity: event AutoSwapThresholdUpdated(uint256 oldThreshold, uint256 newThreshold)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchAutoSwapThresholdUpdated(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenAutoSwapThresholdUpdated) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "AutoSwapThresholdUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenAutoSwapThresholdUpdated)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "AutoSwapThresholdUpdated", log); err != nil {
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

// ParseAutoSwapThresholdUpdated is a log parse operation binding the contract event 0xe4351c45b53ffb7ebad0b66cc0f1a3dfe2963c099421eeaded141104df39206a.
//
// Solidity: event AutoSwapThresholdUpdated(uint256 oldThreshold, uint256 newThreshold)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseAutoSwapThresholdUpdated(log types.Log) (*VirtualAgentTokenAutoSwapThresholdUpdated, error) {
	event := new(VirtualAgentTokenAutoSwapThresholdUpdated)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "AutoSwapThresholdUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenExternalCallErrorIterator is returned from FilterExternalCallError and is used to iterate over the raw logs and unpacked data for ExternalCallError events raised by the VirtualAgentToken contract.
type VirtualAgentTokenExternalCallErrorIterator struct {
	Event *VirtualAgentTokenExternalCallError // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenExternalCallErrorIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenExternalCallError)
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
		it.Event = new(VirtualAgentTokenExternalCallError)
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
func (it *VirtualAgentTokenExternalCallErrorIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenExternalCallErrorIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenExternalCallError represents a ExternalCallError event raised by the VirtualAgentToken contract.
type VirtualAgentTokenExternalCallError struct {
	Identifier *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterExternalCallError is a free log retrieval operation binding the contract event 0x60dc41faad9fe4f70f304dcef26d96d71e98ec8e21e4a340921d94dfe46307dc.
//
// Solidity: event ExternalCallError(uint256 identifier)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterExternalCallError(opts *bind.FilterOpts) (*VirtualAgentTokenExternalCallErrorIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "ExternalCallError")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenExternalCallErrorIterator{contract: _VirtualAgentToken.contract, event: "ExternalCallError", logs: logs, sub: sub}, nil
}

// WatchExternalCallError is a free log subscription operation binding the contract event 0x60dc41faad9fe4f70f304dcef26d96d71e98ec8e21e4a340921d94dfe46307dc.
//
// Solidity: event ExternalCallError(uint256 identifier)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchExternalCallError(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenExternalCallError) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "ExternalCallError")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenExternalCallError)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "ExternalCallError", log); err != nil {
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

// ParseExternalCallError is a log parse operation binding the contract event 0x60dc41faad9fe4f70f304dcef26d96d71e98ec8e21e4a340921d94dfe46307dc.
//
// Solidity: event ExternalCallError(uint256 identifier)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseExternalCallError(log types.Log) (*VirtualAgentTokenExternalCallError, error) {
	event := new(VirtualAgentTokenExternalCallError)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "ExternalCallError", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenInitialLiquidityAddedIterator is returned from FilterInitialLiquidityAdded and is used to iterate over the raw logs and unpacked data for InitialLiquidityAdded events raised by the VirtualAgentToken contract.
type VirtualAgentTokenInitialLiquidityAddedIterator struct {
	Event *VirtualAgentTokenInitialLiquidityAdded // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenInitialLiquidityAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenInitialLiquidityAdded)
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
		it.Event = new(VirtualAgentTokenInitialLiquidityAdded)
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
func (it *VirtualAgentTokenInitialLiquidityAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenInitialLiquidityAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenInitialLiquidityAdded represents a InitialLiquidityAdded event raised by the VirtualAgentToken contract.
type VirtualAgentTokenInitialLiquidityAdded struct {
	TokenA  *big.Int
	TokenB  *big.Int
	LpToken *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialLiquidityAdded is a free log retrieval operation binding the contract event 0xbf59dda00152e02f20e18cab7307c8afe0714e7f69cf24a1377cbbddcb40f9bb.
//
// Solidity: event InitialLiquidityAdded(uint256 tokenA, uint256 tokenB, uint256 lpToken)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterInitialLiquidityAdded(opts *bind.FilterOpts) (*VirtualAgentTokenInitialLiquidityAddedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "InitialLiquidityAdded")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenInitialLiquidityAddedIterator{contract: _VirtualAgentToken.contract, event: "InitialLiquidityAdded", logs: logs, sub: sub}, nil
}

// WatchInitialLiquidityAdded is a free log subscription operation binding the contract event 0xbf59dda00152e02f20e18cab7307c8afe0714e7f69cf24a1377cbbddcb40f9bb.
//
// Solidity: event InitialLiquidityAdded(uint256 tokenA, uint256 tokenB, uint256 lpToken)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchInitialLiquidityAdded(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenInitialLiquidityAdded) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "InitialLiquidityAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenInitialLiquidityAdded)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "InitialLiquidityAdded", log); err != nil {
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

// ParseInitialLiquidityAdded is a log parse operation binding the contract event 0xbf59dda00152e02f20e18cab7307c8afe0714e7f69cf24a1377cbbddcb40f9bb.
//
// Solidity: event InitialLiquidityAdded(uint256 tokenA, uint256 tokenB, uint256 lpToken)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseInitialLiquidityAdded(log types.Log) (*VirtualAgentTokenInitialLiquidityAdded, error) {
	event := new(VirtualAgentTokenInitialLiquidityAdded)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "InitialLiquidityAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the VirtualAgentToken contract.
type VirtualAgentTokenInitializedIterator struct {
	Event *VirtualAgentTokenInitialized // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenInitialized)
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
		it.Event = new(VirtualAgentTokenInitialized)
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
func (it *VirtualAgentTokenInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenInitialized represents a Initialized event raised by the VirtualAgentToken contract.
type VirtualAgentTokenInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterInitialized(opts *bind.FilterOpts) (*VirtualAgentTokenInitializedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenInitializedIterator{contract: _VirtualAgentToken.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenInitialized) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenInitialized)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseInitialized(log types.Log) (*VirtualAgentTokenInitialized, error) {
	event := new(VirtualAgentTokenInitialized)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenLimitsUpdatedIterator is returned from FilterLimitsUpdated and is used to iterate over the raw logs and unpacked data for LimitsUpdated events raised by the VirtualAgentToken contract.
type VirtualAgentTokenLimitsUpdatedIterator struct {
	Event *VirtualAgentTokenLimitsUpdated // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenLimitsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenLimitsUpdated)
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
		it.Event = new(VirtualAgentTokenLimitsUpdated)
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
func (it *VirtualAgentTokenLimitsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenLimitsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenLimitsUpdated represents a LimitsUpdated event raised by the VirtualAgentToken contract.
type VirtualAgentTokenLimitsUpdated struct {
	OldMaxTokensPerTransaction *big.Int
	NewMaxTokensPerTransaction *big.Int
	OldMaxTokensPerWallet      *big.Int
	NewMaxTokensPerWallet      *big.Int
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterLimitsUpdated is a free log retrieval operation binding the contract event 0xe3eb5d4eccdae2d96efa105f65c8db865f9fc72984f2b879a27448fed50d1815.
//
// Solidity: event LimitsUpdated(uint256 oldMaxTokensPerTransaction, uint256 newMaxTokensPerTransaction, uint256 oldMaxTokensPerWallet, uint256 newMaxTokensPerWallet)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterLimitsUpdated(opts *bind.FilterOpts) (*VirtualAgentTokenLimitsUpdatedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "LimitsUpdated")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenLimitsUpdatedIterator{contract: _VirtualAgentToken.contract, event: "LimitsUpdated", logs: logs, sub: sub}, nil
}

// WatchLimitsUpdated is a free log subscription operation binding the contract event 0xe3eb5d4eccdae2d96efa105f65c8db865f9fc72984f2b879a27448fed50d1815.
//
// Solidity: event LimitsUpdated(uint256 oldMaxTokensPerTransaction, uint256 newMaxTokensPerTransaction, uint256 oldMaxTokensPerWallet, uint256 newMaxTokensPerWallet)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchLimitsUpdated(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenLimitsUpdated) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "LimitsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenLimitsUpdated)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "LimitsUpdated", log); err != nil {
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

// ParseLimitsUpdated is a log parse operation binding the contract event 0xe3eb5d4eccdae2d96efa105f65c8db865f9fc72984f2b879a27448fed50d1815.
//
// Solidity: event LimitsUpdated(uint256 oldMaxTokensPerTransaction, uint256 newMaxTokensPerTransaction, uint256 oldMaxTokensPerWallet, uint256 newMaxTokensPerWallet)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseLimitsUpdated(log types.Log) (*VirtualAgentTokenLimitsUpdated, error) {
	event := new(VirtualAgentTokenLimitsUpdated)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "LimitsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenLiquidityPoolAddedIterator is returned from FilterLiquidityPoolAdded and is used to iterate over the raw logs and unpacked data for LiquidityPoolAdded events raised by the VirtualAgentToken contract.
type VirtualAgentTokenLiquidityPoolAddedIterator struct {
	Event *VirtualAgentTokenLiquidityPoolAdded // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenLiquidityPoolAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenLiquidityPoolAdded)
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
		it.Event = new(VirtualAgentTokenLiquidityPoolAdded)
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
func (it *VirtualAgentTokenLiquidityPoolAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenLiquidityPoolAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenLiquidityPoolAdded represents a LiquidityPoolAdded event raised by the VirtualAgentToken contract.
type VirtualAgentTokenLiquidityPoolAdded struct {
	AddedPool common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLiquidityPoolAdded is a free log retrieval operation binding the contract event 0xb893f883ef734b712208a877459424ee509832c57e0461fb1ac99ed4d42f2d89.
//
// Solidity: event LiquidityPoolAdded(address addedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterLiquidityPoolAdded(opts *bind.FilterOpts) (*VirtualAgentTokenLiquidityPoolAddedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "LiquidityPoolAdded")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenLiquidityPoolAddedIterator{contract: _VirtualAgentToken.contract, event: "LiquidityPoolAdded", logs: logs, sub: sub}, nil
}

// WatchLiquidityPoolAdded is a free log subscription operation binding the contract event 0xb893f883ef734b712208a877459424ee509832c57e0461fb1ac99ed4d42f2d89.
//
// Solidity: event LiquidityPoolAdded(address addedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchLiquidityPoolAdded(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenLiquidityPoolAdded) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "LiquidityPoolAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenLiquidityPoolAdded)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "LiquidityPoolAdded", log); err != nil {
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

// ParseLiquidityPoolAdded is a log parse operation binding the contract event 0xb893f883ef734b712208a877459424ee509832c57e0461fb1ac99ed4d42f2d89.
//
// Solidity: event LiquidityPoolAdded(address addedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseLiquidityPoolAdded(log types.Log) (*VirtualAgentTokenLiquidityPoolAdded, error) {
	event := new(VirtualAgentTokenLiquidityPoolAdded)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "LiquidityPoolAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenLiquidityPoolCreatedIterator is returned from FilterLiquidityPoolCreated and is used to iterate over the raw logs and unpacked data for LiquidityPoolCreated events raised by the VirtualAgentToken contract.
type VirtualAgentTokenLiquidityPoolCreatedIterator struct {
	Event *VirtualAgentTokenLiquidityPoolCreated // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenLiquidityPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenLiquidityPoolCreated)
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
		it.Event = new(VirtualAgentTokenLiquidityPoolCreated)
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
func (it *VirtualAgentTokenLiquidityPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenLiquidityPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenLiquidityPoolCreated represents a LiquidityPoolCreated event raised by the VirtualAgentToken contract.
type VirtualAgentTokenLiquidityPoolCreated struct {
	AddedPool common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLiquidityPoolCreated is a free log retrieval operation binding the contract event 0x969ffc8569f9af3993220e04ac05164e5db4e3d9f8b1a47f64e7de9a04b8ea2f.
//
// Solidity: event LiquidityPoolCreated(address addedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterLiquidityPoolCreated(opts *bind.FilterOpts) (*VirtualAgentTokenLiquidityPoolCreatedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "LiquidityPoolCreated")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenLiquidityPoolCreatedIterator{contract: _VirtualAgentToken.contract, event: "LiquidityPoolCreated", logs: logs, sub: sub}, nil
}

// WatchLiquidityPoolCreated is a free log subscription operation binding the contract event 0x969ffc8569f9af3993220e04ac05164e5db4e3d9f8b1a47f64e7de9a04b8ea2f.
//
// Solidity: event LiquidityPoolCreated(address addedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchLiquidityPoolCreated(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenLiquidityPoolCreated) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "LiquidityPoolCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenLiquidityPoolCreated)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "LiquidityPoolCreated", log); err != nil {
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

// ParseLiquidityPoolCreated is a log parse operation binding the contract event 0x969ffc8569f9af3993220e04ac05164e5db4e3d9f8b1a47f64e7de9a04b8ea2f.
//
// Solidity: event LiquidityPoolCreated(address addedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseLiquidityPoolCreated(log types.Log) (*VirtualAgentTokenLiquidityPoolCreated, error) {
	event := new(VirtualAgentTokenLiquidityPoolCreated)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "LiquidityPoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenLiquidityPoolRemovedIterator is returned from FilterLiquidityPoolRemoved and is used to iterate over the raw logs and unpacked data for LiquidityPoolRemoved events raised by the VirtualAgentToken contract.
type VirtualAgentTokenLiquidityPoolRemovedIterator struct {
	Event *VirtualAgentTokenLiquidityPoolRemoved // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenLiquidityPoolRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenLiquidityPoolRemoved)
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
		it.Event = new(VirtualAgentTokenLiquidityPoolRemoved)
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
func (it *VirtualAgentTokenLiquidityPoolRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenLiquidityPoolRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenLiquidityPoolRemoved represents a LiquidityPoolRemoved event raised by the VirtualAgentToken contract.
type VirtualAgentTokenLiquidityPoolRemoved struct {
	RemovedPool common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterLiquidityPoolRemoved is a free log retrieval operation binding the contract event 0x59c3fbcae88f30e9b0e35c132a7f68c53231dffa4722f197c7ecb0ee013eee60.
//
// Solidity: event LiquidityPoolRemoved(address removedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterLiquidityPoolRemoved(opts *bind.FilterOpts) (*VirtualAgentTokenLiquidityPoolRemovedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "LiquidityPoolRemoved")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenLiquidityPoolRemovedIterator{contract: _VirtualAgentToken.contract, event: "LiquidityPoolRemoved", logs: logs, sub: sub}, nil
}

// WatchLiquidityPoolRemoved is a free log subscription operation binding the contract event 0x59c3fbcae88f30e9b0e35c132a7f68c53231dffa4722f197c7ecb0ee013eee60.
//
// Solidity: event LiquidityPoolRemoved(address removedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchLiquidityPoolRemoved(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenLiquidityPoolRemoved) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "LiquidityPoolRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenLiquidityPoolRemoved)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "LiquidityPoolRemoved", log); err != nil {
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

// ParseLiquidityPoolRemoved is a log parse operation binding the contract event 0x59c3fbcae88f30e9b0e35c132a7f68c53231dffa4722f197c7ecb0ee013eee60.
//
// Solidity: event LiquidityPoolRemoved(address removedPool)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseLiquidityPoolRemoved(log types.Log) (*VirtualAgentTokenLiquidityPoolRemoved, error) {
	event := new(VirtualAgentTokenLiquidityPoolRemoved)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "LiquidityPoolRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the VirtualAgentToken contract.
type VirtualAgentTokenOwnershipTransferStartedIterator struct {
	Event *VirtualAgentTokenOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenOwnershipTransferStarted)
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
		it.Event = new(VirtualAgentTokenOwnershipTransferStarted)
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
func (it *VirtualAgentTokenOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the VirtualAgentToken contract.
type VirtualAgentTokenOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VirtualAgentTokenOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenOwnershipTransferStartedIterator{contract: _VirtualAgentToken.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenOwnershipTransferStarted)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseOwnershipTransferStarted(log types.Log) (*VirtualAgentTokenOwnershipTransferStarted, error) {
	event := new(VirtualAgentTokenOwnershipTransferStarted)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the VirtualAgentToken contract.
type VirtualAgentTokenOwnershipTransferredIterator struct {
	Event *VirtualAgentTokenOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenOwnershipTransferred)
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
		it.Event = new(VirtualAgentTokenOwnershipTransferred)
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
func (it *VirtualAgentTokenOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenOwnershipTransferred represents a OwnershipTransferred event raised by the VirtualAgentToken contract.
type VirtualAgentTokenOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VirtualAgentTokenOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenOwnershipTransferredIterator{contract: _VirtualAgentToken.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenOwnershipTransferred)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseOwnershipTransferred(log types.Log) (*VirtualAgentTokenOwnershipTransferred, error) {
	event := new(VirtualAgentTokenOwnershipTransferred)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenProjectTaxBasisPointsChangedIterator is returned from FilterProjectTaxBasisPointsChanged and is used to iterate over the raw logs and unpacked data for ProjectTaxBasisPointsChanged events raised by the VirtualAgentToken contract.
type VirtualAgentTokenProjectTaxBasisPointsChangedIterator struct {
	Event *VirtualAgentTokenProjectTaxBasisPointsChanged // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenProjectTaxBasisPointsChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenProjectTaxBasisPointsChanged)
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
		it.Event = new(VirtualAgentTokenProjectTaxBasisPointsChanged)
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
func (it *VirtualAgentTokenProjectTaxBasisPointsChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenProjectTaxBasisPointsChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenProjectTaxBasisPointsChanged represents a ProjectTaxBasisPointsChanged event raised by the VirtualAgentToken contract.
type VirtualAgentTokenProjectTaxBasisPointsChanged struct {
	OldBuyBasisPoints  *big.Int
	NewBuyBasisPoints  *big.Int
	OldSellBasisPoints *big.Int
	NewSellBasisPoints *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterProjectTaxBasisPointsChanged is a free log retrieval operation binding the contract event 0x8da1f77a22734510b762a9625e69e737d7c0cc48984e810e5802fb341eb80a3e.
//
// Solidity: event ProjectTaxBasisPointsChanged(uint256 oldBuyBasisPoints, uint256 newBuyBasisPoints, uint256 oldSellBasisPoints, uint256 newSellBasisPoints)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterProjectTaxBasisPointsChanged(opts *bind.FilterOpts) (*VirtualAgentTokenProjectTaxBasisPointsChangedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "ProjectTaxBasisPointsChanged")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenProjectTaxBasisPointsChangedIterator{contract: _VirtualAgentToken.contract, event: "ProjectTaxBasisPointsChanged", logs: logs, sub: sub}, nil
}

// WatchProjectTaxBasisPointsChanged is a free log subscription operation binding the contract event 0x8da1f77a22734510b762a9625e69e737d7c0cc48984e810e5802fb341eb80a3e.
//
// Solidity: event ProjectTaxBasisPointsChanged(uint256 oldBuyBasisPoints, uint256 newBuyBasisPoints, uint256 oldSellBasisPoints, uint256 newSellBasisPoints)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchProjectTaxBasisPointsChanged(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenProjectTaxBasisPointsChanged) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "ProjectTaxBasisPointsChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenProjectTaxBasisPointsChanged)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "ProjectTaxBasisPointsChanged", log); err != nil {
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

// ParseProjectTaxBasisPointsChanged is a log parse operation binding the contract event 0x8da1f77a22734510b762a9625e69e737d7c0cc48984e810e5802fb341eb80a3e.
//
// Solidity: event ProjectTaxBasisPointsChanged(uint256 oldBuyBasisPoints, uint256 newBuyBasisPoints, uint256 oldSellBasisPoints, uint256 newSellBasisPoints)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseProjectTaxBasisPointsChanged(log types.Log) (*VirtualAgentTokenProjectTaxBasisPointsChanged, error) {
	event := new(VirtualAgentTokenProjectTaxBasisPointsChanged)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "ProjectTaxBasisPointsChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenProjectTaxRecipientUpdatedIterator is returned from FilterProjectTaxRecipientUpdated and is used to iterate over the raw logs and unpacked data for ProjectTaxRecipientUpdated events raised by the VirtualAgentToken contract.
type VirtualAgentTokenProjectTaxRecipientUpdatedIterator struct {
	Event *VirtualAgentTokenProjectTaxRecipientUpdated // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenProjectTaxRecipientUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenProjectTaxRecipientUpdated)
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
		it.Event = new(VirtualAgentTokenProjectTaxRecipientUpdated)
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
func (it *VirtualAgentTokenProjectTaxRecipientUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenProjectTaxRecipientUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenProjectTaxRecipientUpdated represents a ProjectTaxRecipientUpdated event raised by the VirtualAgentToken contract.
type VirtualAgentTokenProjectTaxRecipientUpdated struct {
	Treasury common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterProjectTaxRecipientUpdated is a free log retrieval operation binding the contract event 0xa4eea51cd2f21eac6612ba054a363ae2fd59698fc258ab414313cd73f69f2b85.
//
// Solidity: event ProjectTaxRecipientUpdated(address treasury)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterProjectTaxRecipientUpdated(opts *bind.FilterOpts) (*VirtualAgentTokenProjectTaxRecipientUpdatedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "ProjectTaxRecipientUpdated")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenProjectTaxRecipientUpdatedIterator{contract: _VirtualAgentToken.contract, event: "ProjectTaxRecipientUpdated", logs: logs, sub: sub}, nil
}

// WatchProjectTaxRecipientUpdated is a free log subscription operation binding the contract event 0xa4eea51cd2f21eac6612ba054a363ae2fd59698fc258ab414313cd73f69f2b85.
//
// Solidity: event ProjectTaxRecipientUpdated(address treasury)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchProjectTaxRecipientUpdated(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenProjectTaxRecipientUpdated) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "ProjectTaxRecipientUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenProjectTaxRecipientUpdated)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "ProjectTaxRecipientUpdated", log); err != nil {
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

// ParseProjectTaxRecipientUpdated is a log parse operation binding the contract event 0xa4eea51cd2f21eac6612ba054a363ae2fd59698fc258ab414313cd73f69f2b85.
//
// Solidity: event ProjectTaxRecipientUpdated(address treasury)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseProjectTaxRecipientUpdated(log types.Log) (*VirtualAgentTokenProjectTaxRecipientUpdated, error) {
	event := new(VirtualAgentTokenProjectTaxRecipientUpdated)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "ProjectTaxRecipientUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenRevenueAutoSwapIterator is returned from FilterRevenueAutoSwap and is used to iterate over the raw logs and unpacked data for RevenueAutoSwap events raised by the VirtualAgentToken contract.
type VirtualAgentTokenRevenueAutoSwapIterator struct {
	Event *VirtualAgentTokenRevenueAutoSwap // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenRevenueAutoSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenRevenueAutoSwap)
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
		it.Event = new(VirtualAgentTokenRevenueAutoSwap)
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
func (it *VirtualAgentTokenRevenueAutoSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenRevenueAutoSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenRevenueAutoSwap represents a RevenueAutoSwap event raised by the VirtualAgentToken contract.
type VirtualAgentTokenRevenueAutoSwap struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterRevenueAutoSwap is a free log retrieval operation binding the contract event 0x39fbac1eb0daf83acde3c782641c6b377e75f747a8001aa218f6f6121fcf325f.
//
// Solidity: event RevenueAutoSwap()
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterRevenueAutoSwap(opts *bind.FilterOpts) (*VirtualAgentTokenRevenueAutoSwapIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "RevenueAutoSwap")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenRevenueAutoSwapIterator{contract: _VirtualAgentToken.contract, event: "RevenueAutoSwap", logs: logs, sub: sub}, nil
}

// WatchRevenueAutoSwap is a free log subscription operation binding the contract event 0x39fbac1eb0daf83acde3c782641c6b377e75f747a8001aa218f6f6121fcf325f.
//
// Solidity: event RevenueAutoSwap()
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchRevenueAutoSwap(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenRevenueAutoSwap) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "RevenueAutoSwap")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenRevenueAutoSwap)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "RevenueAutoSwap", log); err != nil {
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

// ParseRevenueAutoSwap is a log parse operation binding the contract event 0x39fbac1eb0daf83acde3c782641c6b377e75f747a8001aa218f6f6121fcf325f.
//
// Solidity: event RevenueAutoSwap()
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseRevenueAutoSwap(log types.Log) (*VirtualAgentTokenRevenueAutoSwap, error) {
	event := new(VirtualAgentTokenRevenueAutoSwap)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "RevenueAutoSwap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the VirtualAgentToken contract.
type VirtualAgentTokenTransferIterator struct {
	Event *VirtualAgentTokenTransfer // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenTransfer)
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
		it.Event = new(VirtualAgentTokenTransfer)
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
func (it *VirtualAgentTokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenTransfer represents a Transfer event raised by the VirtualAgentToken contract.
type VirtualAgentTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*VirtualAgentTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenTransferIterator{contract: _VirtualAgentToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenTransfer)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "Transfer", log); err != nil {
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
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseTransfer(log types.Log) (*VirtualAgentTokenTransfer, error) {
	event := new(VirtualAgentTokenTransfer)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenValidCallerAddedIterator is returned from FilterValidCallerAdded and is used to iterate over the raw logs and unpacked data for ValidCallerAdded events raised by the VirtualAgentToken contract.
type VirtualAgentTokenValidCallerAddedIterator struct {
	Event *VirtualAgentTokenValidCallerAdded // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenValidCallerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenValidCallerAdded)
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
		it.Event = new(VirtualAgentTokenValidCallerAdded)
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
func (it *VirtualAgentTokenValidCallerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenValidCallerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenValidCallerAdded represents a ValidCallerAdded event raised by the VirtualAgentToken contract.
type VirtualAgentTokenValidCallerAdded struct {
	AddedValidCaller [32]byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterValidCallerAdded is a free log retrieval operation binding the contract event 0xf7d7abaf8b0e82705f2ef671054dd11a306d870da0bbb8be1ff24bd0096de7ba.
//
// Solidity: event ValidCallerAdded(bytes32 addedValidCaller)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterValidCallerAdded(opts *bind.FilterOpts) (*VirtualAgentTokenValidCallerAddedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "ValidCallerAdded")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenValidCallerAddedIterator{contract: _VirtualAgentToken.contract, event: "ValidCallerAdded", logs: logs, sub: sub}, nil
}

// WatchValidCallerAdded is a free log subscription operation binding the contract event 0xf7d7abaf8b0e82705f2ef671054dd11a306d870da0bbb8be1ff24bd0096de7ba.
//
// Solidity: event ValidCallerAdded(bytes32 addedValidCaller)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchValidCallerAdded(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenValidCallerAdded) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "ValidCallerAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenValidCallerAdded)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "ValidCallerAdded", log); err != nil {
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

// ParseValidCallerAdded is a log parse operation binding the contract event 0xf7d7abaf8b0e82705f2ef671054dd11a306d870da0bbb8be1ff24bd0096de7ba.
//
// Solidity: event ValidCallerAdded(bytes32 addedValidCaller)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseValidCallerAdded(log types.Log) (*VirtualAgentTokenValidCallerAdded, error) {
	event := new(VirtualAgentTokenValidCallerAdded)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "ValidCallerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VirtualAgentTokenValidCallerRemovedIterator is returned from FilterValidCallerRemoved and is used to iterate over the raw logs and unpacked data for ValidCallerRemoved events raised by the VirtualAgentToken contract.
type VirtualAgentTokenValidCallerRemovedIterator struct {
	Event *VirtualAgentTokenValidCallerRemoved // Event containing the contract specifics and raw log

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
func (it *VirtualAgentTokenValidCallerRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VirtualAgentTokenValidCallerRemoved)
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
		it.Event = new(VirtualAgentTokenValidCallerRemoved)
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
func (it *VirtualAgentTokenValidCallerRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VirtualAgentTokenValidCallerRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VirtualAgentTokenValidCallerRemoved represents a ValidCallerRemoved event raised by the VirtualAgentToken contract.
type VirtualAgentTokenValidCallerRemoved struct {
	RemovedValidCaller [32]byte
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterValidCallerRemoved is a free log retrieval operation binding the contract event 0xdd5aeaec2032ed464aed048b9014721d48de827cef3d77f78f0a76f1f0136dd4.
//
// Solidity: event ValidCallerRemoved(bytes32 removedValidCaller)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) FilterValidCallerRemoved(opts *bind.FilterOpts) (*VirtualAgentTokenValidCallerRemovedIterator, error) {

	logs, sub, err := _VirtualAgentToken.contract.FilterLogs(opts, "ValidCallerRemoved")
	if err != nil {
		return nil, err
	}
	return &VirtualAgentTokenValidCallerRemovedIterator{contract: _VirtualAgentToken.contract, event: "ValidCallerRemoved", logs: logs, sub: sub}, nil
}

// WatchValidCallerRemoved is a free log subscription operation binding the contract event 0xdd5aeaec2032ed464aed048b9014721d48de827cef3d77f78f0a76f1f0136dd4.
//
// Solidity: event ValidCallerRemoved(bytes32 removedValidCaller)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) WatchValidCallerRemoved(opts *bind.WatchOpts, sink chan<- *VirtualAgentTokenValidCallerRemoved) (event.Subscription, error) {

	logs, sub, err := _VirtualAgentToken.contract.WatchLogs(opts, "ValidCallerRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VirtualAgentTokenValidCallerRemoved)
				if err := _VirtualAgentToken.contract.UnpackLog(event, "ValidCallerRemoved", log); err != nil {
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

// ParseValidCallerRemoved is a log parse operation binding the contract event 0xdd5aeaec2032ed464aed048b9014721d48de827cef3d77f78f0a76f1f0136dd4.
//
// Solidity: event ValidCallerRemoved(bytes32 removedValidCaller)
func (_VirtualAgentToken *VirtualAgentTokenFilterer) ParseValidCallerRemoved(log types.Log) (*VirtualAgentTokenValidCallerRemoved, error) {
	event := new(VirtualAgentTokenValidCallerRemoved)
	if err := _VirtualAgentToken.contract.UnpackLog(event, "ValidCallerRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
