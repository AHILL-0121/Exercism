package cryptosquare

import (
	"math"
	"strings"
	"unicode"
)

func Encode(pt string) string {
	var text []rune
	for _, ch := range pt {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
			text = append(text, unicode.ToLower(ch))
		}
	}

	n := len(text)
	if n == 0 {
		return ""
	}

	c := int(math.Ceil(math.Sqrt(float64(n))))
	r := (n + c - 1) / c

	chunks := make([]string, c)
	for col := range chunks {
		chunk := make([]rune, r)
		for row := range chunk {
			if i := row*c + col; i < n {
				chunk[row] = text[i]
			} else {
				chunk[row] = ' '
			}
		}
		chunks[col] = string(chunk)
	}

	return strings.Join(chunks, " ")
}