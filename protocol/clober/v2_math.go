package clober

import (
	"errors"
	"math/big"
	"strconv"

	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/token"
)

var (
	MAX_TICK        = new(big.Int).Sub(new(big.Int).Exp(big.NewInt(2), big.NewInt(19), nil), big.NewInt(1))
	MIN_TICK        = new(big.Int).Neg(MAX_TICK)
	LIQUIDITY_N     = big.NewInt(100)
	PRICE_PRECISION = uint(96)
)

var (
	_R0   = hexToBig("0xfff97272373d413259a46990")
	_R1   = hexToBig("0xfff2e50f5f656932ef12357c")
	_R2   = hexToBig("0xffe5caca7e10e4e61c3624ea")
	_R3   = hexToBig("0xffcb9843d60f6159c9db5883")
	_R4   = hexToBig("0xff973b41fa98c081472e6896")
	_R5   = hexToBig("0xff2ea16466c96a3843ec78b3")
	_R6   = hexToBig("0xfe5dee046a99a2a811c461f1")
	_R7   = hexToBig("0xfcbe86c7900a88aedcffc83b")
	_R8   = hexToBig("0xf987a7253ac413176f2b074c")
	_R9   = hexToBig("0xf3392b0822b70005940c7a39")
	_R10  = hexToBig("0xe7159475a2c29b7443b29c7f")
	_R11  = hexToBig("0xd097f3bdfd2022b8845ad8f7")
	_R12  = hexToBig("0xa9f746462d870fdf8a65dc1f")
	_R13  = hexToBig("0x70d869a156d2a1b890bb3df6")
	_R14  = hexToBig("0x31be135f97d08fd981231505")
	_R15  = hexToBig("0x09aa508b5b7a84e1c677de54")
	_R16  = hexToBig("0x05d6af8dedb81196699c329")
	_R17  = hexToBig("0x02216e584f5fa1ea92604")
	_R18  = hexToBig("0x048a170391f7dc42")
	rList = []*big.Int{_R0, _R1, _R2, _R3, _R4, _R5, _R6, _R7, _R8, _R9, _R10, _R11, _R12, _R13, _R14, _R15, _R16, _R17, _R18}
)

func hexToBig(hexStr string) *big.Int {
	n := new(big.Int)
	n.SetString(hexStr, 0)
	return n
}

func InvertTick(tick *big.Int) *big.Int {
	return new(big.Int).Neg(tick)
}

func InvertPrice(price *big.Int) *big.Int {
	if price.Sign() == 0 {
		return big.NewInt(0)
	}
	twoPrecision := new(big.Int).Lsh(big.NewInt(1), 2*PRICE_PRECISION)
	return new(big.Int).Div(twoPrecision, price)
}

func ToPrice(tick *big.Int) (*big.Int, error) {
	if tick.Cmp(MAX_TICK) > 0 || tick.Cmp(MIN_TICK) < 0 {
		return nil, errors.New("tick is out of range")
	}

	absTick := new(big.Int).Abs(tick)
	price := new(big.Int)

	if absTick.Bit(0) == 1 {
		price.Set(rList[0])
	} else {
		price.Lsh(big.NewInt(1), PRICE_PRECISION)
	}

	for i := 1; i <= 18; i++ {
		if absTick.Bit(i) == 1 {
			price.Mul(price, rList[i])
			price.Rsh(price, PRICE_PRECISION)
		}
	}

	if tick.Sign() > 0 {
		// 2^192 / price
		num := new(big.Int).Lsh(big.NewInt(1), 192)
		price = new(big.Int).Div(num, price)
	}

	return price, nil
}

func Divide(x, y *big.Int, roundUp bool) *big.Int {
	zero := big.NewInt(0)

	if roundUp {
		if x.Cmp(zero) == 0 {
			return big.NewInt(0)
		}
		tmp := new(big.Int).Sub(x, big.NewInt(1))
		tmp.Div(tmp, y)
		return tmp.Add(tmp, big.NewInt(1))
	} else {
		return new(big.Int).Div(x, y)
	}
}

func StrToUint8(s string) uint8 {
	n, err := strconv.ParseUint(s, 10, 8)
	if err != nil {
		return 0
	}
	return uint8(n)
}

func CalculateUnitSize(chainId chain.ChainId, quote token.Token) *big.Int {
	quoteAddress := cloberV2Token(quote)
	if quoteAddress == constants.ZeroAddress {
		return big.NewInt(0).Exp(big.NewInt(10), big.NewInt(12), nil)
	} else if quoteAddress == token.EtherOnChain(chainId).Wrapped().Address() {
		return big.NewInt(0).Exp(big.NewInt(10), big.NewInt(12), nil)
	}

	decimals := int(quote.Decimals()) - 6
	if decimals < 0 {
		decimals = 0
	}
	return big.NewInt(0).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
}
