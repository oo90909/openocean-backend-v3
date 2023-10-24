package abi

import (
	"strings"

	"backend.v3/pkg/cache"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var c = cache.NewLoadableLRUCache[string, *abi.ABI](func(s string) (*abi.ABI, error) {
	v, err := abi.JSON(strings.NewReader(s))
	return &v, err
}, 500)

func Get(s string) (*abi.ABI, error) {
	return c.Get(s)
}
