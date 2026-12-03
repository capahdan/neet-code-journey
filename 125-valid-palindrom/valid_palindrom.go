package validpalindrom

import "strings"

func normalize(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z':
			sb.WriteByte(c)
		case c >= 'A' && c <= 'Z':
			sb.WriteByte(c + 32) // convert to lower case
		case c >= '0' && c <= '9':
			sb.WriteByte(c)
		}

	}

	return sb.String()
}

func IsValidPalindrom(s string) bool {
	s = normalize(s)
	i, j := 0, len(s)-1
	for i <= j {
		if s[i] != s[j] {
			return false
		}
		i++
		j--
	}

	return true
}
