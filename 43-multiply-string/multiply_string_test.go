package multiplystring

import (
	"testing"
)

func TestMultiplyString(t *testing.T) {
	testTable := []struct {
		num1     string
		num2     string
		expected string
	}{
		// {
		// 	num1:     "2",
		// 	num2:     "3",
		// 	expected: "6",
		// },
		{
			num1:     "123",
			num2:     "456",
			expected: "56088",
		},
	}

	for _, tt := range testTable {
		result := multiply(tt.num1, tt.num2)
		if result != tt.expected {
			t.Errorf("multiply(%s,%s) = %s, expected %s", tt.num1, tt.num2, result, tt.expected)
		}
	}
}
