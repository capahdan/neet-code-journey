package validpalindrom

import "testing"

func TestValidPalindrom(t *testing.T) {
	testTable := []struct {
		name   string
		input  string
		expect bool
	}{
		{name: "simple", input: "a1a", expect: true},
		{name: "complex", input: "aBba", expect: true},
		{name: "fail", input: "abc", expect: false},
	}
	for _, test := range testTable {
		t.Run(test.name, func(t *testing.T) {
			got := IsValidPalindrom(test.input)
			if got != test.expect {
				t.Errorf("IsValidPalindrom(%s) = %v; want %v", test.input, got, test.expect)
			}
		})
	}

}
