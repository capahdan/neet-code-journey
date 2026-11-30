package validsudoku

import "testing"

func TestIsValidSudoku(t *testing.T) {
	testTable := []struct {
		input  [][]byte
		expect bool
	}{
		{
			input: [][]byte{
				{'5', '3', '.', '.', '7', '.', '.', '.', '.'},
				{'6', '.', '.', '1', '9', '5', '.', '.', '.'},
				{'.', '9', '8', '.', '.', '.', '.', '6', '.'},
				{'8', '.', '.', '.', '6', '.', '.', '.', '3'},
				{'4', '.', '.', '8', '.', '3', '.', '.', '1'},
				{'7', '.', '.', '.', '2', '.', '.', '.', '6'},
				{'.', '6', '.', '.', '.', '.', '2', '8', '.'},
				{'.', '.', '.', '4', '1', '9', '.', '.', '5'},
				{'.', '.', '.', '.', '8', '.', '.', '7', '9'},
			},
			expect: true,
		},
	}

	for _, test := range testTable {
		if IsValidSudoku(test.input) != test.expect {
			t.Errorf("IsValidSudoku(%v) = %v; expect %v", test.input, IsValidSudoku(test.input), test.expect)
		}
	}

}
