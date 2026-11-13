package pown

import (
	"math"
	"testing"
)

func TestPow(t *testing.T) {
	testTable := []struct {
		x        float64
		n        int
		expected float64
	}{
		// {x: 2.0, n: 10, expected: 1024.0},
		// {x: 2.1, n: 3, expected: 9.261},

		{x: 2.0, n: 5},
		// {x: 2.0, n: -2, expected: 0.25},
		// {x: 0.0, n: 0, expected: 1.0},
		// {x: 1.0, n: 100, expected: 1.0},
		// {x: 0.00001, n: 2147483647, expected: 0.0},
	}

	for _, tt := range testTable {
		res := myPow(tt.x, tt.n)
		if math.Abs(res-tt.expected) > 1e-9 {
			t.Errorf("myPow(%f, %d) = %f; expected %f", tt.x, tt.n, res, tt.expected)
		}
	}
}
