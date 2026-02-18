package main

import (
	"slices"
	"testing"
)

func TestDeadState(t *testing.T) {
	got := deadState(2, 2)
	want := [][]int{
		{0, 0}, {0, 0},
	}

	if !slicesEqual2D(got.st, want) {
		t.Errorf("got %v\nant %v", got, want)
	}
}

func slicesEqual2D(slice1, slice2 [][]int) bool {
	equal := slices.EqualFunc(slice1, slice2, func(s1, s2 []int) bool {
		if len(s1) != len(s2) {
			return false
		}
		return slices.Equal(s1, s2)
	})
	return equal
}
