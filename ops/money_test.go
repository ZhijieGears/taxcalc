package ops

import "testing"

func TestParseMoney(t *testing.T) {
	for s, want := range map[string]Dec{"0": 0, "12.5": 12_500_000, "-0.01": -10_000, "999999999999.99": 999_999_999_999_990_000} {
		if got, ok := ParseMoney(s); !ok || got != want {
			t.Errorf("ParseMoney(%q) = %d, %v; want %d", s, got, ok, want)
		}
	}
	for _, s := range []string{"", "1.", ".5", "1.234", "1e3", "1,5", "+1", "1000000000000", "--1"} {
		if _, ok := ParseMoney(s); ok {
			t.Errorf("ParseMoney(%q) accepted", s)
		}
	}
}

func TestRounding(t *testing.T) {
	for _, c := range []struct {
		a    string
		p    string
		want string
	}{
		{"1080.00", "0", "0.00"},
		{"36000.01", "10", "3600.00"},
		{"0.05", "10", "0.01"},
		{"-0.05", "10", "-0.01"},
		{"0.04", "10", "0.00"},
	} {
		a, _ := ParseMoney(c.a)
		p, _ := ParseDec(c.p)
		got, err := a.Pct(p)
		if err != nil || got.Money() != c.want {
			t.Errorf("%s × %s%% = %s (%v), want %s", c.a, c.p, got.Money(), err, c.want)
		}
	}
	big, _ := ParseMoney("999999999999.99")
	if _, err := big.Mul(big); err == nil {
		t.Error("an overflowing product gave no error")
	}
	if got := Dec(560_005_600).Exact(); got != "560.0056" {
		t.Errorf("Exact = %s", got)
	}
	if got := Dec(3_000_000).Rate(); got != "3" {
		t.Errorf("Rate = %s", got)
	}
}

func TestGrossSearchBounds(t *testing.T) {
	if cent != Dec(unit/100) || limit != Whole(1_000_000_000_000) {
		t.Errorf("cent %d, limit %d: want a cent and 10^12 in millionths", cent, limit)
	}
}
