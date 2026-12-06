package ops

import (
	"testing"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
)

func TestRuleDaysShowOpenEndsEmpty(t *testing.T) {
	if got := day(datapack.OpenTo, datapack.OpenTo); got != "" {
		t.Errorf("open end = %q, want empty", got)
	}
	d := datapack.Day(time.Date(2023, 8, 28, 0, 0, 0, 0, time.UTC))
	if got := day(d, datapack.OpenTo); got != "2023-08-28" {
		t.Errorf("day = %q, want 2023-08-28", got)
	}
}
