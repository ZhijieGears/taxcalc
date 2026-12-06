package ops

import (
	"errors"

	"github.com/ZhijieGears/taxcalc/gen"
)

func Grosser(country string) (func(*Rules, gen.GrossFromNetItem) gen.GrossFromNetResult, bool) {
	switch country {
	case "CN":
		return grossCN, true
	}
	return nil, false
}

func grossInvalid(f *fields) gen.GrossFromNetResult {
	return gen.GrossFromNetResult{Problems: f.sorted(), Rules: []gen.RuleUsed{}}
}

const cent = Dec(unit / 100)

const limit = Dec(1_000_000_000_000 * unit)

var errNoGross = errors.New("no gross below the limit reaches the net")

type segment struct{ lo, hi Dec }

func smallestGross(segments []segment, target Dec, net func(Dec) (Dec, error)) (Dec, error) {
	best := Dec(-1)
	for _, s := range segments {
		hi := s.hi
		if hi == 0 {
			hi = limit
		}
		if hi < s.lo {
			continue
		}
		top, err := net(hi)
		if err != nil {
			return 0, err
		}
		if top < target {
			continue
		}
		lo, up := s.lo/cent, hi/cent
		for lo < up {
			mid := lo + (up-lo)/2
			n, err := net(mid * cent)
			if err != nil {
				return 0, err
			}
			if n >= target {
				up = mid
			} else {
				lo = mid + 1
			}
		}
		if g := lo * cent; best < 0 || g < best {
			best = g
		}
	}
	if best < 0 {
		return 0, errNoGross
	}
	return best, nil
}
