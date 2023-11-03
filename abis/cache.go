package abis

import (
	"strings"

	"backend.v3/pkg/cache"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var c = cache.NewLoadableLRUCache[string, *abi.ABI](func(s string) (*abi.ABI, error) {
	v, err := abi.JSON(strings.NewReader(s))
	return &v, err
}, 100)

func Get(s string) *abi.ABI {
	v, err := c.Get(s)
	if err != nil {
		panic(err)
	}
	return v
}
