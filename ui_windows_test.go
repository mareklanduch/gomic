//go:build windows

package main

import "testing"

func TestWindowHeightFollowsThinMeters(t *testing.T) {
	cases := []struct {
		thin []bool
		want int
	}{
		{[]bool{false}, 8 + 38 + 2 + 12 + 8},
		{[]bool{true}, 8 + 10 + 2 + 12 + 8},
		{[]bool{false, false}, 8 + 38 + 10 + 38 + 2 + 12 + 8},
		{[]bool{false, true}, 8 + 38 + 4 + 10 + 2 + 12 + 8},
		{[]bool{true, true}, 8 + 10 + 4 + 10 + 2 + 12 + 8},
	}
	for _, c := range cases {
		if got := winHeight(c.thin); got != c.want {
			t.Errorf("winHeight(%v) = %d, want %d", c.thin, got, c.want)
		}
	}
}
