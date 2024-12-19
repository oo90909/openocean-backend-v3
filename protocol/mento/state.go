package mento

import (
	"math/big"
	"time"

	"backend.v3/abis/generated/mento"
	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

var (
	constantSum     = common.HexToAddress("0xDebED1F6f6ce9F6e73AA25F95acBFFE2397550Fb")
	constantProduct = common.HexToAddress("0x0c07126d0CB30E66eF7553Cc7C37143B4f06DddB")
)

type mentoAsset struct {
	Reserve *big.Int `json:"rsv"`
	Stable  bool     `json:"st"`
}

func (a *mentoAsset) overflow(amount *big.Int) bool {
	return !a.Stable && amount.Cmp(a.Reserve) > 0
}

type mentoState struct {
	Bucket0          *big.Int       `json:"b0"`
	Bucket1          *big.Int       `json:"b1"`
	PricingModule    common.Address `json:"pm"`
	LastBucketUpdate *big.Int       `json:"lbu"`
	ReportExpired    bool           `json:"exp"`
	NumRates         *big.Int       `json:"nr"`
	MedianTimestamp  *big.Int       `json:"mts"`
	MedianRate       []*big.Int     `json:"mr"`
	Asset0           *mentoAsset    `json:"a0"`
	Asset1           *mentoAsset    `json:"a1"`

	config mento.IBiPoolManagerPoolConfig
}

func (s *mentoState) compute(from, to token.Token, reversed bool, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	input = new(big.Int).Mul(input, constants.BigPows[18-from.Decimals()])
	bucketIn, bucketOut := s.updateBucketsIfNecessary(s.Bucket0, s.Bucket1)
	asset := s.Asset1
	if reversed {
		bucketIn, bucketOut = bucketOut, bucketIn
		asset = s.Asset0
	}
	switch s.PricingModule {
	case constantSum:
		output = s.constantSum(bucketIn, bucketOut, s.config.Spread.Value, input)
	case constantProduct:
		output = s.constantProduct(bucketIn, bucketOut, s.config.Spread.Value, input)
	default:
		output = new(big.Int)
	}
	output = output.Quo(output, constants.BigPows[18-to.Decimals()])
	if asset != nil && asset.overflow(output) {
		output.SetUint64(0)
	}
	return
}

func (s *mentoState) constantSum(bucketIn, bucketOut, spread, amount *big.Int) *big.Int {
	input := multiply(subtract(fixed1, spread), fixed(amount))
	numerator := multiply(input, fixed(bucketOut))
	denominator := fixed(bucketIn)
	return numerator.Quo(numerator, denominator)
}

func (s *mentoState) constantProduct(bucketIn, bucketOut, spread, amount *big.Int) *big.Int {
	input := multiply(subtract(fixed1, spread), fixed(amount))
	numerator := multiply(input, fixed(bucketOut))
	denominator := add(fixed(bucketIn), input)
	return numerator.Quo(numerator, denominator)
}

func (s *mentoState) updateBucketsIfNecessary(bucket0, bucket1 *big.Int) (*big.Int, *big.Int) {
	if s.shouldUpdateBuckets() {
		bucket0 = new(big.Int).Set(s.config.StablePoolResetSize)
		bucket1 = new(big.Int).Mul(s.MedianRate[1], bucket0)
		bucket1 = bucket1.Quo(bucket1, s.MedianRate[0])
	}
	return bucket0, bucket1
}

func (s *mentoState) shouldUpdateBuckets() bool {
	now := big.NewInt(time.Now().Unix())
	hasValidMedian := s.oracleHasValidMedian(now)
	if s.PricingModule == constantSum && !hasValidMedian {
		panic("no valid median")
	}
	return now.Cmp(new(big.Int).Add(s.LastBucketUpdate, s.config.ReferenceRateResetFrequency)) >= 0 && hasValidMedian
}

func (s *mentoState) oracleHasValidMedian(now *big.Int) bool {
	now = new(big.Int).Sub(now, s.config.ReferenceRateResetFrequency)
	return !s.ReportExpired && s.NumRates.Cmp(s.config.MinimumReports) >= 0 && s.MedianTimestamp.Cmp(now) > 0
}
