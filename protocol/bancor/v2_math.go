package bancor

import (
	"math/big"
	"sync"

	"backend.v3/constants"
)

var (
	fixed1    = asBigInt("0x080000000000000000000000000000000")
	fixed2    = asBigInt("0x100000000000000000000000000000000")
	maxNum    = asBigInt("0x200000000000000000000000000000000")
	maxWeight = constants.BigPows[6]

	minPrecision uint = 32
	maxPrecision uint = 127

	ln2Numerator   = asBigInt("0x3f80fe03f80fe03f80fe03f80fe03f8")
	ln2Denominator = asBigInt("0x5b9de1d10bf4103d647b0955897ba80")

	maxOptLog = asBigInt("0x15bf0a8b1457695355fb8ac404e7a79e3")
	maxOptExp = asBigInt("0x800000000000000000000000000000000")
)

var maxExpArray = []*big.Int{
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	constants.BigZero,
	asBigInt("0x1c35fedd14ffffffffffffffffffffffff"),
	asBigInt("0x1b0ce43b323fffffffffffffffffffffff"),
	asBigInt("0x19f0028ec1ffffffffffffffffffffffff"),
	asBigInt("0x18ded91f0e7fffffffffffffffffffffff"),
	asBigInt("0x17d8ec7f0417ffffffffffffffffffffff"),
	asBigInt("0x16ddc6556cdbffffffffffffffffffffff"),
	asBigInt("0x15ecf52776a1ffffffffffffffffffffff"),
	asBigInt("0x15060c256cb2ffffffffffffffffffffff"),
	asBigInt("0x1428a2f98d72ffffffffffffffffffffff"),
	asBigInt("0x13545598e5c23fffffffffffffffffffff"),
	asBigInt("0x1288c4161ce1dfffffffffffffffffffff"),
	asBigInt("0x11c592761c666fffffffffffffffffffff"),
	asBigInt("0x110a688680a757ffffffffffffffffffff"),
	asBigInt("0x1056f1b5bedf77ffffffffffffffffffff"),
	asBigInt("0x0faadceceeff8bffffffffffffffffffff"),
	asBigInt("0x0f05dc6b27edadffffffffffffffffffff"),
	asBigInt("0x0e67a5a25da4107fffffffffffffffffff"),
	asBigInt("0x0dcff115b14eedffffffffffffffffffff"),
	asBigInt("0x0d3e7a392431239fffffffffffffffffff"),
	asBigInt("0x0cb2ff529eb71e4fffffffffffffffffff"),
	asBigInt("0x0c2d415c3db974afffffffffffffffffff"),
	asBigInt("0x0bad03e7d883f69bffffffffffffffffff"),
	asBigInt("0x0b320d03b2c343d5ffffffffffffffffff"),
	asBigInt("0x0abc25204e02828dffffffffffffffffff"),
	asBigInt("0x0a4b16f74ee4bb207fffffffffffffffff"),
	asBigInt("0x09deaf736ac1f569ffffffffffffffffff"),
	asBigInt("0x0976bd9952c7aa957fffffffffffffffff"),
	asBigInt("0x09131271922eaa606fffffffffffffffff"),
	asBigInt("0x08b380f3558668c46fffffffffffffffff"),
	asBigInt("0x0857ddf0117efa215bffffffffffffffff"),
	asBigInt("0x07ffffffffffffffffffffffffffffffff"),
	asBigInt("0x07abbf6f6abb9d087fffffffffffffffff"),
	asBigInt("0x075af62cbac95f7dfa7fffffffffffffff"),
	asBigInt("0x070d7fb7452e187ac13fffffffffffffff"),
	asBigInt("0x06c3390ecc8af379295fffffffffffffff"),
	asBigInt("0x067c00a3b07ffc01fd6fffffffffffffff"),
	asBigInt("0x0637b647c39cbb9d3d27ffffffffffffff"),
	asBigInt("0x05f63b1fc104dbd39587ffffffffffffff"),
	asBigInt("0x05b771955b36e12f7235ffffffffffffff"),
	asBigInt("0x057b3d49dda84556d6f6ffffffffffffff"),
	asBigInt("0x054183095b2c8ececf30ffffffffffffff"),
	asBigInt("0x050a28be635ca2b888f77fffffffffffff"),
	asBigInt("0x04d5156639708c9db33c3fffffffffffff"),
	asBigInt("0x04a23105873875bd52dfdfffffffffffff"),
	asBigInt("0x0471649d87199aa990756fffffffffffff"),
	asBigInt("0x04429a21a029d4c1457cfbffffffffffff"),
	asBigInt("0x0415bc6d6fb7dd71af2cb3ffffffffffff"),
	asBigInt("0x03eab73b3bbfe282243ce1ffffffffffff"),
	asBigInt("0x03c1771ac9fb6b4c18e229ffffffffffff"),
	asBigInt("0x0399e96897690418f785257fffffffffff"),
	asBigInt("0x0373fc456c53bb779bf0ea9fffffffffff"),
	asBigInt("0x034f9e8e490c48e67e6ab8bfffffffffff"),
	asBigInt("0x032cbfd4a7adc790560b3337ffffffffff"),
	asBigInt("0x030b50570f6e5d2acca94613ffffffffff"),
	asBigInt("0x02eb40f9f620fda6b56c2861ffffffffff"),
	asBigInt("0x02cc8340ecb0d0f520a6af58ffffffffff"),
	asBigInt("0x02af09481380a0a35cf1ba02ffffffffff"),
	asBigInt("0x0292c5bdd3b92ec810287b1b3fffffffff"),
	asBigInt("0x0277abdcdab07d5a77ac6d6b9fffffffff"),
	asBigInt("0x025daf6654b1eaa55fd64df5efffffffff"),
	asBigInt("0x0244c49c648baa98192dce88b7ffffffff"),
	asBigInt("0x022ce03cd5619a311b2471268bffffffff"),
	asBigInt("0x0215f77c045fbe885654a44a0fffffffff"),
	asBigInt("0x01ffffffffffffffffffffffffffffffff"),
	asBigInt("0x01eaefdbdaaee7421fc4d3ede5ffffffff"),
	asBigInt("0x01d6bd8b2eb257df7e8ca57b09bfffffff"),
	asBigInt("0x01c35fedd14b861eb0443f7f133fffffff"),
	asBigInt("0x01b0ce43b322bcde4a56e8ada5afffffff"),
	asBigInt("0x019f0028ec1fff007f5a195a39dfffffff"),
	asBigInt("0x018ded91f0e72ee74f49b15ba527ffffff"),
	asBigInt("0x017d8ec7f04136f4e5615fd41a63ffffff"),
	asBigInt("0x016ddc6556cdb84bdc8d12d22e6fffffff"),
	asBigInt("0x015ecf52776a1155b5bd8395814f7fffff"),
	asBigInt("0x015060c256cb23b3b3cc3754cf40ffffff"),
	asBigInt("0x01428a2f98d728ae223ddab715be3fffff"),
	asBigInt("0x013545598e5c23276ccf0ede68034fffff"),
	asBigInt("0x01288c4161ce1d6f54b7f61081194fffff"),
	asBigInt("0x011c592761c666aa641d5a01a40f17ffff"),
	asBigInt("0x0110a688680a7530515f3e6e6cfdcdffff"),
	asBigInt("0x01056f1b5bedf75c6bcb2ce8aed428ffff"),
	asBigInt("0x00faadceceeff8a0890f3875f008277fff"),
	asBigInt("0x00f05dc6b27edad306388a600f6ba0bfff"),
	asBigInt("0x00e67a5a25da41063de1495d5b18cdbfff"),
	asBigInt("0x00dcff115b14eedde6fc3aa5353f2e4fff"),
	asBigInt("0x00d3e7a3924312399f9aae2e0f868f8fff"),
	asBigInt("0x00cb2ff529eb71e41582cccd5a1ee26fff"),
	asBigInt("0x00c2d415c3db974ab32a51840c0b67edff"),
	asBigInt("0x00bad03e7d883f69ad5b0a186184e06bff"),
	asBigInt("0x00b320d03b2c343d4829abd6075f0cc5ff"),
	asBigInt("0x00abc25204e02828d73c6e80bcdb1a95bf"),
	asBigInt("0x00a4b16f74ee4bb2040a1ec6c15fbbf2df"),
	asBigInt("0x009deaf736ac1f569deb1b5ae3f36c130f"),
	asBigInt("0x00976bd9952c7aa957f5937d790ef65037"),
	asBigInt("0x009131271922eaa6064b73a22d0bd4f2bf"),
	asBigInt("0x008b380f3558668c46c91c49a2f8e967b9"),
	asBigInt("0x00857ddf0117efa215952912839f6473e6"),
}

func crossReserveTargetAmount(sourceBalance, sourceWeight, targetBalance, targetWeight, amount *big.Int) *big.Int {
	if sourceBalance.Cmp(constants.BigZero) <= 0 || targetBalance.Cmp(constants.BigZero) <= 0 {
		panic("crossReserveTargetAmount: invalid balance")
	}
	if sourceWeight.Cmp(constants.BigZero) <= 0 || sourceWeight.Cmp(maxWeight) > 0 || targetWeight.Cmp(constants.BigZero) <= 0 || targetWeight.Cmp(maxWeight) > 0 {
		panic("crossReserveTargetAmount: invalid weight")
	}

	if sourceWeight.Cmp(targetWeight) == 0 {
		r := new(big.Int).Mul(targetBalance, amount)
		return r.Quo(r, new(big.Int).Add(sourceBalance, amount))
	}
	r, precision := power(new(big.Int).Add(sourceBalance, amount), sourceBalance, sourceWeight, targetWeight)
	return r.Quo(new(big.Int).Sub(new(big.Int).Mul(targetBalance, r), new(big.Int).Lsh(targetBalance, precision)), r)
}

func power(baseN, baseD, expN, expD *big.Int) (*big.Int, uint) {
	if baseN.Cmp(maxNum) >= 0 {
		panic("power: base")
	}

	base := new(big.Int).Mul(baseN, fixed1)
	base = base.Quo(base, baseD)
	var baseL *big.Int
	if base.Cmp(maxOptLog) < 0 {
		baseL = optimalLog(base)
	} else {
		baseL = generalLog(base)
	}

	baseL = baseL.Mul(baseL, expN).Quo(baseL, expD)
	if baseL.Cmp(maxOptExp) < 0 {
		return optimalExp(baseL), maxPrecision
	}
	precision := findPositionInMaxExpArray(baseL)
	return generalExp(baseL.Rsh(baseL, maxPrecision-precision), precision), precision
}

func optimalLog(x *big.Int) *big.Int {
	r := new(big.Int)
	x = new(big.Int).Set(x)

	if x.Cmp(asBigInt("0xd3094c70f034de4b96ff7d5b6f99fcd8")) >= 0 {
		r = r.Add(r, asBigInt("0x40000000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0xd3094c70f034de4b96ff7d5b6f99fcd8"))
	}
	if x.Cmp(asBigInt("0xa45af1e1f40c333b3de1db4dd55f29a7")) >= 0 {
		r = r.Add(r, asBigInt("0x20000000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0xa45af1e1f40c333b3de1db4dd55f29a7"))
	}
	if x.Cmp(asBigInt("0x910b022db7ae67ce76b441c27035c6a1")) >= 0 {
		r = r.Add(r, asBigInt("0x10000000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0x910b022db7ae67ce76b441c27035c6a1"))
	}
	if x.Cmp(asBigInt("0x88415abbe9a76bead8d00cf112e4d4a8")) >= 0 {
		r = r.Add(r, asBigInt("0x08000000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0x88415abbe9a76bead8d00cf112e4d4a8"))
	}
	if x.Cmp(asBigInt("0x84102b00893f64c705e841d5d4064bd3")) >= 0 {
		r = r.Add(r, asBigInt("0x04000000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0x84102b00893f64c705e841d5d4064bd3"))
	}
	if x.Cmp(asBigInt("0x8204055aaef1c8bd5c3259f4822735a2")) >= 0 {
		r = r.Add(r, asBigInt("0x02000000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0x8204055aaef1c8bd5c3259f4822735a2"))
	}
	if x.Cmp(asBigInt("0x810100ab00222d861931c15e39b44e99")) >= 0 {
		r = r.Add(r, asBigInt("0x01000000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0x810100ab00222d861931c15e39b44e99"))
	}
	if x.Cmp(asBigInt("0x808040155aabbbe9451521693554f733")) >= 0 {
		r = r.Add(r, asBigInt("0x00800000000000000000000000000000"))
		x = x.Mul(x, fixed1).Quo(x, asBigInt("0x808040155aabbbe9451521693554f733"))
	}

	y := new(big.Int).Sub(x, fixed1)
	z := new(big.Int).Set(y)
	w := new(big.Int).Quo(new(big.Int).Mul(y, y), fixed1)
	t := new(big.Int)

	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x100000000000000000000000000000000"), y)).Quo(t, asBigInt("0x100000000000000000000000000000000")))
	z = z.Mul(z, w).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x0aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"), y)).Quo(t, asBigInt("0x200000000000000000000000000000000")))
	z = z.Mul(z, w).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x099999999999999999999999999999999"), y)).Quo(t, asBigInt("0x300000000000000000000000000000000")))
	z = z.Mul(z, w).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x092492492492492492492492492492492"), y)).Quo(t, asBigInt("0x400000000000000000000000000000000")))
	z = z.Mul(z, w).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x08e38e38e38e38e38e38e38e38e38e38e"), y)).Quo(t, asBigInt("0x500000000000000000000000000000000")))
	z = z.Mul(z, w).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x08ba2e8ba2e8ba2e8ba2e8ba2e8ba2e8b"), y)).Quo(t, asBigInt("0x600000000000000000000000000000000")))
	z = z.Mul(z, w).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x089d89d89d89d89d89d89d89d89d89d89"), y)).Quo(t, asBigInt("0x700000000000000000000000000000000")))
	z = z.Mul(z, w).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, new(big.Int).Sub(asBigInt("0x088888888888888888888888888888888"), y)).Quo(t, asBigInt("0x800000000000000000000000000000000")))

	return r
}

func generalLog(x *big.Int) *big.Int {
	r := new(big.Int)
	x = new(big.Int).Set(x)

	if x.Cmp(fixed2) >= 0 {
		count := floorLog2(new(big.Int).Quo(x, fixed1))
		x = x.Rsh(x, uint(count.Uint64()))
		r = r.Mul(count, fixed1)
	}

	if x.Cmp(fixed1) > 0 {
		for i := maxPrecision; i > 0; i-- {
			x = x.Mul(x, x).Quo(x, fixed1)
			if x.Cmp(fixed2) >= 0 {
				x = x.Rsh(x, 1)
				r = r.Add(r, new(big.Int).Lsh(constants.BigOne, i-1))
			}
		}
	}

	return r.Mul(r, ln2Numerator).Quo(r, ln2Denominator)
}

func floorLog2(n *big.Int) *big.Int {
	r := new(big.Int)

	if n.Cmp(big.NewInt(256)) < 0 {
		for n.Cmp(constants.BigOne) > 0 {
			n.Rsh(n, 1)
			r.Add(r, constants.BigOne)
		}
	} else {
		for s := uint(128); s > 0; s >>= 1 {
			if n.Cmp(new(big.Int).Lsh(constants.BigOne, s)) >= 0 {
				n.Rsh(n, s)
				r = r.Or(r, new(big.Int).SetUint64(uint64(s)))
			}
		}
	}

	return r
}

func optimalExp(x *big.Int) *big.Int {
	r := new(big.Int)

	y := new(big.Int).Rem(x, asBigInt("0x10000000000000000000000000000000"))
	z := new(big.Int).Set(y)
	t := new(big.Int)

	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x10e1b3be415a0000")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x05a0913f6b1e0000")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0168244fdac78000")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x004807432bc18000")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x000c0135dca04000")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0001b707b1cdc000")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x000036e0f639b800")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x00000618fee9f800")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0000009c197dcc00")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0000000e30dce400")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x000000012ebd1300")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0000000017499f00")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0000000001a9d480")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x00000000001c6380")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x000000000001c638")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0000000000001ab8")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x000000000000017c")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0000000000000014")))
	z = z.Mul(z, y).Quo(z, fixed1)
	r = r.Add(r, t.Mul(z, asBigInt("0x0000000000000001")))
	r = r.Quo(r, asBigInt("0x21c3677c82b40000")).Add(r, y).Add(r, fixed1)

	if new(big.Int).And(x, asBigInt("0x010000000000000000000000000000000")).Cmp(constants.BigZero) != 0 {
		r = r.Mul(r, asBigInt("0x1c3d6a24ed82218787d624d3e5eba95f9")).Quo(r, asBigInt("0x18ebef9eac820ae8682b9793ac6d1e776"))
	}
	if new(big.Int).And(x, asBigInt("0x020000000000000000000000000000000")).Cmp(constants.BigZero) != 0 {
		r = r.Mul(r, asBigInt("0x18ebef9eac820ae8682b9793ac6d1e778")).Quo(r, asBigInt("0x1368b2fc6f9609fe7aceb46aa619baed4"))
	}
	if new(big.Int).And(x, asBigInt("0x040000000000000000000000000000000")).Cmp(constants.BigZero) != 0 {
		r = r.Mul(r, asBigInt("0x1368b2fc6f9609fe7aceb46aa619baed5")).Quo(r, asBigInt("0x0bc5ab1b16779be3575bd8f0520a9f21f"))
	}
	if new(big.Int).And(x, asBigInt("0x080000000000000000000000000000000")).Cmp(constants.BigZero) != 0 {
		r = r.Mul(r, asBigInt("0x0bc5ab1b16779be3575bd8f0520a9f21e")).Quo(r, asBigInt("0x0454aaa8efe072e7f6ddbab84b40a55c9"))
	}
	if new(big.Int).And(x, asBigInt("0x100000000000000000000000000000000")).Cmp(constants.BigZero) != 0 {
		r = r.Mul(r, asBigInt("0x0454aaa8efe072e7f6ddbab84b40a55c5")).Quo(r, asBigInt("0x00960aadc109e7a3bf4578099615711ea"))
	}
	if new(big.Int).And(x, asBigInt("0x200000000000000000000000000000000")).Cmp(constants.BigZero) != 0 {
		r = r.Mul(r, asBigInt("0x00960aadc109e7a3bf4578099615711d7")).Quo(r, asBigInt("0x0002bf84208204f5977f9a8cf01fdce3d"))
	}
	if new(big.Int).And(x, asBigInt("0x400000000000000000000000000000000")).Cmp(constants.BigZero) != 0 {
		r = r.Mul(r, asBigInt("0x0002bf84208204f5977f9a8cf01fdc307")).Quo(r, asBigInt("0x0000003c6ab775dd0b95b4cbee7e65d11"))
	}

	return r
}

func generalExp(x *big.Int, precision uint) *big.Int {
	r := new(big.Int)
	y := new(big.Int).Set(x)
	t := new(big.Int)

	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x3442c4e6074a82f1797f72ac0000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x116b96f757c380fb287fd0e40000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x045ae5bdd5f0e03eca1ff4390000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00defabf91302cd95b9ffda50000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x002529ca9832b22439efff9b8000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00054f1cf12bd04e516b6da88000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000a9e39e257a09ca2d6db51000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x000012e066e7b839fa050c309000000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x000001e33d7d926c329a1ad1a800000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000002bee513bdb4a6b19b5f800000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000003a9316fa79b88eccf2a00000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000048177ebe1fa812375200000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000005263fe90242dcbacf00000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x000000000057e22099c030d94100000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000000057e22099c030d9410000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000000000052b6b54569976310000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000000000004985f67696bf748000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x000000000000003dea12ea99e498000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000000000000031880f2214b6e000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x000000000000000025bcff56eb36000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x000000000000000001b722e10ab1000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000000000000001317c70077000")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000000000000000000cba84aafa00")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000000000000000000082573a0a00")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000000000000000000005035ad900")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x000000000000000000000002f881b00")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000000000000000000001b29340")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x00000000000000000000000000efc40")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000000000000000000000007fe0")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000000000000000000000000420")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000000000000000000000000021")))
	y = y.Mul(y, x).Rsh(y, precision)
	r = r.Add(r, t.Mul(y, asBigInt("0x0000000000000000000000000000001")))

	return r.Quo(r, asBigInt("0x688589cc0e9505e2f2fee5580000000")).Add(r, x).Add(r, new(big.Int).Lsh(constants.BigOne, precision))
}

func findPositionInMaxExpArray(x *big.Int) uint {
	low := minPrecision
	high := maxPrecision
	for low+1 < high {
		mid := (low + high) / 2
		if maxExpArray[mid].Cmp(x) >= 0 {
			low = mid
		} else {
			high = mid
		}
	}
	if maxExpArray[high].Cmp(x) >= 0 {
		return high
	}
	if maxExpArray[low].Cmp(x) >= 0 {
		return low
	}
	panic("findPositionInMaxExpArray: maxExpArray")
}

func calculateFeeToEquilibrium(ps, ss, pw, sw, pr, sr, factor *big.Int) *big.Int {
	x := new(big.Int).Mul(ps, pr)
	x = x.Mul(x, sw)
	y := new(big.Int).Mul(ss, sr)
	y = y.Mul(y, pw)
	if y.Cmp(x) > 0 {
		return x.Sub(y, x).Mul(x, factor).Mul(x, big.NewInt(20)).Quo(x, y)
	}
	return x.SetUint64(0)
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
