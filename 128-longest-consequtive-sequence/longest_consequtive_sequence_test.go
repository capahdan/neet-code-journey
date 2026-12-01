package longestconsequtivesequence

import "testing"

func TestLongestConsecutive(t *testing.T) {
	tests := []struct {
		nums     []int
		expected int
	}{
		{[]int{100, 4, 200, 1, 3, 2}, 4},
	}

	for _, test := range tests {
		result := LongestConsecutive(test.nums)
		if result != test.expected {
			t.Errorf("LongestConsecutive(%v) = %d; want %d", test.nums, result, test.expected)
		}
	}
}
