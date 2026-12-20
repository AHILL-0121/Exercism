package diamond

import (
	"errors"
	"strings"
)

func Gen(char byte) (string, error) {
	if char < 'A' || char > 'Z' {
		return "", errors.New("invalid character: must be an uppercase letter A-Z")
	}

	n := int(char - 'A')
	size := 2*n + 1

	rows := make([]string, n+1)
	for i := 0; i <= n; i++ {
		row := []byte(strings.Repeat(" ", size))
		letter := byte('A' + i)
		row[n-i] = letter
		row[n+i] = letter
		rows[i] = string(row)
	}

	result := make([]string, 0, size)
	result = append(result, rows...)
	for i := n - 1; i >= 0; i-- {
		result = append(result, rows[i])
	}

	return strings.Join(result, "\n"), nil
}