package ops

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestProblemsMatchContract(t *testing.T) {
	b, err := os.ReadFile("../contract/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "\n    ProblemCode:\n")
	m := regexp.MustCompile(`x-extensible-enum: \[([^\]]*)\]`).FindStringSubmatch(s[i:])
	if i < 0 || m == nil {
		t.Fatal("contract has no ProblemCode with an x-extensible-enum")
	}
	var want, got []string
	for _, v := range strings.Split(m[1], ",") {
		want = append(want, strings.TrimSpace(v))
	}
	for _, p := range Problems {
		got = append(got, string(p))
	}
	if !slices.Equal(got, want) {
		t.Errorf("Problems = %v, contract lists %v", got, want)
	}
}
