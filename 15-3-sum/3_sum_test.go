package sum

import (
	"reflect"
	"testing"
)

func Test3Sum(t *testing.T) {
	testTable := []struct {
		num      []int
		expected [][]int
	}{

		{
			num:      []int{-1, 0, 1, 2, -1, -4},
			expected: [][]int{{-1, -1, 2}, {-1, 0, 1}},
		},
	}

	for _, tt := range testTable {

		result := threeSum(tt.num)
		if !reflect.DeepEqual(result, tt.expected) {
			t.Errorf("For input %v expected %v but got %v", tt.num, tt.expected, result)
		}

	}

}
