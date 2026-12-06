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

// gremlins v0.7.0 reports mutants of constant expressions as not covered: every grossFromNet case depends on these.
const (
	cent  = Dec(unit / 100)
	limit = Dec(1_000_000_000_000 * unit)
)

var errNoGross = errors.New("no gross below the limit reaches the net")

type segment struct{ lo, hi Dec }

// Under 财税〔2018〕164号 the bonus's tax jumps at each bracket, so net falls there: the segments split the gross at the
// brackets, in ascending order, net does not decrease inside one, and the first whose top reaches target holds the
// smallest gross.
func smallestGross(segments []segment, target Dec, net func(Dec) (Dec, error)) (Dec, error) {
	for _, s := range segments {
		hi := s.hi
		if hi == 0 {
			hi = limit
		}
		// gremlins v0.7.0 CONDITIONALS_BOUNDARY (hi <= s.lo) equals this: hi == lo would take two brackets a cent
		// apart, which no rule has.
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
		return lo * cent, nil
	}
	return 0, errNoGross
}
