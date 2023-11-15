package route

import (
	"fmt"

	"backend.v3/constants/chain"
	"backend.v3/token"
	"golang.org/x/exp/slices"
)

type Connectors []token.Token

func (c Connectors) Contains(t token.Token) bool {
	return slices.ContainsFunc[[]token.Token](c, func(v token.Token) bool { return v.Equals(t) })
}

func (c Connectors) AddLast(tokens ...token.Token) (Connectors, bool) {
	r := c[:]
	ok := false
	for _, token := range tokens {
		if token != nil && !token.Blank() && !r.Contains(token) {
			r = append(r, token)
			ok = true
		}
	}
	return r, ok
}

func (c Connectors) AddFirst(tokens ...token.Token) (Connectors, bool) {
	r := make(Connectors, 0)
	for _, token := range tokens {
		if token != nil && !token.Blank() && !c.Contains(token) {
			r = append(r, token)
		}
	}
	return append(r, c...), len(r) > 0
}

func (c Connectors) Exclude(tokens ...token.Token) Connectors {
	r := c[:]
	for _, t := range tokens {
		if i := slices.IndexFunc[[]token.Token](r, func(v token.Token) bool { return v.Equals(t) }); i >= 0 {
			r = slices.Delete[[]token.Token](r, i, i+1)
		}
	}
	return r
}

func (c Connectors) Partition(deepLevel uint8, stables int) []Connectors {
	r := make([]Connectors, 0)
	switch deepLevel {
	case 0:
		r = append(r, Connectors{})
	case 1:
		for _, t := range c {
			r = append(r, Connectors{t})
		}
	case 2:
		for i := 0; i < len(c); i++ {
			first := c[i]
			innerStables := stables
			if first.Stable() {
				innerStables++
			}
			for j := i + 1; j < len(c); j++ {
				second := c[j]
				if (second.Stable() && innerStables > 2) || first.Equals(second) {
					continue
				}
				r = append(r, Connectors{first, second}, Connectors{second, first})
			}
		}
	case 3:
		for i := 0; i < len(c); i++ {
			first := c[i]
			innerStables := stables
			if first.Stable() {
				innerStables++
			}
			for j := i + 1; j < len(c); j++ {
				second := c[j]
				secondInnerStables := innerStables
				if second.Stable() {
					secondInnerStables++
				}
				if (secondInnerStables > 3) || first.Equals(second) {
					continue
				}
				for k := j + 1; k < len(c); k++ {
					third := c[k]
					if (third.Stable() && secondInnerStables > 2) || first.Equals(third) || second.Equals(third) {
						continue
					}
					r = append(
						r,
						Connectors{first, second, third},
						Connectors{first, third, second},
						Connectors{second, first, third},
						Connectors{second, third, first},
						Connectors{third, first, second},
						Connectors{third, second, first},
					)
				}
			}
		}
	default:
		panic(fmt.Sprintf("deep level %d too large", deepLevel))
	}
	return r
}

func (c Connectors) StableCount() int {
	stables := 0
	for _, t := range c {
		if t.Stable() {
			stables += 1
		}
	}
	return stables
}

func (c Connectors) Hash() string {
	h := []byte("")
	for _, t := range c {
		h = append(h, t.Address().Bytes()...)
	}
	return string(h)
}

func DefaultConnectorsOfChain(chainId chain.ChainId) Connectors {
	return defaultConnectors[chainId]
}
