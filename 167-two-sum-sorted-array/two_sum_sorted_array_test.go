package twosumsortedarray

import (
	"reflect"
	"testing"
)

func TestTwoSum(t *testing.T) {
	testTable := []struct {
		numbers  []int
		target   int
		expected []int
	}{
		{
			numbers:  []int{2, 7, 11, 15},
			target:   9,
			expected: []int{1, 2},
		},
		{
			numbers:  []int{2, 3, 4},
			target:   6,
			expected: []int{1, 3},
		},
		{
			numbers:  []int{-1, 0},
			target:   -1,
			expected: []int{1, 2},
		},
	}

	for _, v := range testTable {
		if res := TwoSum(v.numbers, v.target); !reflect.DeepEqual(res, v.expected) {
			t.Errorf("For input %v, expected %v, got %v", v.numbers, v.expected, res)
		}
	}
}
