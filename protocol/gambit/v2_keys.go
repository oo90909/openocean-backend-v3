package gambit

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	swapImpactExpoentFactorHash         = hashString("SWAP_IMPACT_EXPONENT_FACTOR")
	swapImpactFactorHash                = hashString("SWAP_IMPACT_FACTOR")
	maxUiFeeFactorHash                  = hashString("MAX_UI_FEE_FACTOR")
	swapImpactPoolAmountHash            = hashString("SWAP_IMPACT_POOL_AMOUNT")
	swapFeeFactorHash                   = hashString("SWAP_FEE_FACTOR")
	poolAmountHash                      = hashString("POOL_AMOUNT")
	virtualMarketIdHash                 = hashString("VIRTUAL_MARKET_ID")
	virtualInventoryForSwapsHash        = hashString("VIRTUAL_INVENTORY_FOR_SWAPS")
	estimatedGasFeeMultiplierFactorHash = hashString("ESTIMATED_GAS_FEE_MULTIPLIER_FACTOR")
	singleSwapGasLimitHash              = hashString("SINGLE_SWAP_GAS_LIMIT")
	swapOrderGasLimitHash               = hashString("SWAP_ORDER_GAS_LIMIT")
	estimatedGasFeeBaseAmountV21Hash    = hashString("ESTIMATED_GAS_FEE_BASE_AMOUNT_V2_1")
	estimatedGasFeePerOraclePriceHash   = hashString("ESTIMATED_GAS_FEE_PER_ORACLE_PRICE")
	maxPoolAmountHash                   = hashString("MAX_POOL_AMOUNT")
)

func hashString(key string) common.Hash {
	return hashData([]string{"string"}, []any{key})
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

func poolAmountKey(market, token common.Address) common.Hash {
	return hashData([]string{"bytes32", "address", "address"}, []interface{}{poolAmountHash, market, token})
}

func virtualMarketIdKey(market common.Address) common.Hash {
	return hashData([]string{"bytes32", "address"}, []interface{}{virtualMarketIdHash, market})
}

func virtualInventoryForSwapsKey(virtualMarketId common.Hash, is bool) common.Hash {
	return hashData([]string{"bytes32", "bytes32", "bool"}, []interface{}{virtualInventoryForSwapsHash, virtualMarketId, is})
}

func swapImpactFactorKey(market common.Address, isPositive bool) common.Hash {
	return hashData([]string{"bytes32", "address", "bool"}, []interface{}{swapImpactFactorHash, market, isPositive})
}

func swapImpactExponentFactorKey(market common.Address) common.Hash {
	return hashData([]string{"bytes32", "address"}, []interface{}{swapImpactExpoentFactorHash, market})
}

func swapImpactPoolAmountKey(market, token common.Address) common.Hash {
	return hashData([]string{"bytes32", "address", "address"}, []interface{}{swapImpactPoolAmountHash, market, token})
}

func uiFeeFactorKey(account common.Address) common.Hash {
	return hashData([]string{"address"}, []interface{}{account})
}

func swapFeeFactorKey(market common.Address, forPositiveImpact bool) common.Hash {
	return hashData([]string{"bytes32", "address", "bool"}, []interface{}{swapFeeFactorHash, market, forPositiveImpact})
}

func maxPoolAmountKey(market, token common.Address) common.Hash {
	return hashData([]string{"bytes32", "address", "address"}, []interface{}{maxPoolAmountHash, market, token})
}
