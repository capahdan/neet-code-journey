package validsudoku

type Key struct {
	A, B int
	Val  byte
}

func IsValidSudoku(board [][]byte) bool {
	seen := make(map[Key]bool)

	for i := range board {
		for j := range board[i] {
			v := board[i][j]
			if v == '.' {
				continue
			}

			row := Key{0, i, v}
			col := Key{1, j, v}
			box := Key{2, (i/3)*3 + j/3, v}

			if seen[row] || seen[col] || seen[box] {
				return false
			}
			seen[row] = true
			seen[col] = true
			seen[box] = true
		}
	}
	return true
}
