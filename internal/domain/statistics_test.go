package domain

import "testing"

func TestMergingMatchesSequentialAggregation(t *testing.T) {
	var left, right, all Statistics
	for i, x := range []int{-99, 4, 5, -20, 201, 0} {
		all.Observe(x)
		if i%2 == 0 {
			left.Observe(x)
		} else {
			right.Observe(x)
		}
	}
	left.Merge(right)
	left.Merge(Statistics{})
	if left != all || all.Min != -99 || all.Max != 201 || all.Mean() != 15 {
		t.Fatal(left, all)
	}
}
func TestNegativeAndPositiveTies(t *testing.T) {
	for _, tc := range []struct{ sum, count, want int64 }{{-3, 2, -1}, {3, 2, 2}, {-5, 3, -2}, {-4, 3, -1}} {
		if got := (Statistics{Count: tc.count, Sum: tc.sum}).Mean(); got != int(tc.want) {
			t.Fatal(tc, got)
		}
	}
}
