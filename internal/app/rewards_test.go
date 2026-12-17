package app

import (
	"testing"
	"time"
)

func TestLevelAndStreaks(t *testing.T) {
	if n, _, next := Level(30); n != 2 || next != 80 {
		t.Fatal(n, next)
	}
	now := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	for _, c := range []struct {
		days         []time.Time
		current, max int
	}{{nil, 0, 0}, {[]time.Time{day(13), day(12), day(9), day(8), day(7)}, 2, 3}, {[]time.Time{day(12)}, 1, 1}, {[]time.Time{day(10), day(9)}, 0, 2}} {
		if cur, lon := Streaks(c.days, now); cur != c.current || lon != c.max {
			t.Fatal(c.days, cur, lon)
		}
	}
}
