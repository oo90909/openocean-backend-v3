package prb

import (
	"math/big"
	"sync"

	"backend.v3/constants"
)

func Exp2(x *big.Int) *big.Int {
	result, _ := new(big.Int).SetString("0x800000000000000000000000000000000000000000000000", 0)
	y := new(big.Int)

	if y.And(x, asBigInt("0xFF00000000000000")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x8000000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x16A09E667F3BCC909")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x4000000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1306FE0A31B7152DF")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x2000000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1172B83C7D517ADCE")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x1000000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10B5586CF9890F62A")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x800000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1059B0D31585743AE")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x400000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x102C9A3E778060EE7")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x200000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10163DA9FB33356D8")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x100000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100B1AFA5ABCBED61")).Rsh(result, 64)
		}
	}

	if y.And(x, asBigInt("0xFF000000000000")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x80000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10058C86DA1C09EA2")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x40000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1002C605E2E8CEC50")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x20000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100162F3904051FA1")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x10000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000B175EFFDC76BA")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x8000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100058BA01FB9F96D")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x4000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10002C5CC37DA9492")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x2000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000162E525EE0547")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x1000000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000B17255775C04")).Rsh(result, 64)
		}
	}

	if y.And(x, asBigInt("0xFF0000000000")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x800000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000058B91B5BC9AE")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x400000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100002C5C89D5EC6D")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x200000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000162E43F4F831")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x100000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000B1721BCFC9A")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x80000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000058B90CF1E6E")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x40000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000002C5C863B73F")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x20000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000162E430E5A2")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x10000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000B172183551")).Rsh(result, 64)
		}
	}

	if y.And(x, asBigInt("0xFF00000000")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x8000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000058B90C0B49")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x4000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000002C5C8601CC")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x2000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000162E42FFF0")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x1000000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000B17217FBB")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x800000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000058B90BFCE")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x400000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000002C5C85FE3")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x200000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000162E42FF1")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x100000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000B17217F8")).Rsh(result, 64)
		}
	}

	if y.And(x, asBigInt("0xFF000000")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x80000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000058B90BFC")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x40000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000002C5C85FE")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x20000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000162E42FF")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x10000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000B17217F")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x8000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000058B90C0")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x4000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000002C5C860")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x2000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000162E430")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x1000000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000B17218")).Rsh(result, 64)
		}
	}

	if y.And(x, asBigInt("0xFF0000")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x800000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000058B90C")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x400000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000002C5C86")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x200000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000162E43")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x100000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000000B1721")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x80000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000058B91")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x40000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000002C5C8")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x20000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000000162E4")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x10000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000000B172")).Rsh(result, 64)
		}
	}

	if y.And(x, asBigInt("0xFF00")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x8000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000000058B9")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x4000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000002C5D")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x2000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000000162E")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x1000")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000B17")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x800")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000000058C")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x400")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000000002C6")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x200")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000163")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x100")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x100000000000000B1")).Rsh(result, 64)
		}
	}

	if y.And(x, asBigInt("0xFF")).Cmp(constants.BigZero) > 0 {
		if y.And(x, asBigInt("0x80")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000059")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x40")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000000002C")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x20")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000016")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x10")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x1000000000000000B")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x8")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000006")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x4")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000003")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x2")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000001")).Rsh(result, 64)
		}
		if y.And(x, asBigInt("0x1")).Cmp(constants.BigZero) > 0 {
			result.Mul(result, asBigInt("0x10000000000000001")).Rsh(result, 64)
		}
	}

	return result.Mul(result, constants.BigPows[18]).Rsh(result, 191-uint(new(big.Int).Rsh(x, 64).Uint64()))
}

var bigInts sync.Map

func asBigInt(s string) *big.Int {
	if v, ok := bigInts.Load(s); ok {
		return v.(*big.Int)
	}
	b, _ := new(big.Int).SetString(s, 0)
	bigInts.LoadOrStore(s, b)
	return b
}
