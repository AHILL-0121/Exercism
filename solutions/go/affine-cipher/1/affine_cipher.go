package affinecipher

import (
	"errors"
	"strings"
	"unicode"
)

const m = 26

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// mmi finds the modular multiplicative inverse of a mod m.
func mmi(a int) int {
	a = ((a % m) + m) % m
	for x := 1; x < m; x++ {
		if (a*x)%m == 1 {
			return x
		}
	}
	return 0
}

func mod(n int) int {
	return ((n % m) + m) % m
}

func Encode(text string, a, b int) (string, error) {
	if gcd(mod(a), m) != 1 {
		return "", errors.New("a and m must be coprime")
	}

	var sb strings.Builder
	count := 0

	for _, r := range strings.ToLower(text) {
		switch {
		case r >= 'a' && r <= 'z':
			x := int(r - 'a')
			y := mod(a*x + b)
			r = rune('a' + y)
		case unicode.IsDigit(r):
			// digits pass through unchanged
		default:
			continue
		}

		if count > 0 && count%5 == 0 {
			sb.WriteRune(' ')
		}
		sb.WriteRune(r)
		count++
	}

	return sb.String(), nil
}

func Decode(text string, a, b int) (string, error) {
	if gcd(mod(a), m) != 1 {
		return "", errors.New("a and m must be coprime")
	}

	inv := mmi(a)
	var sb strings.Builder

	for _, r := range strings.ToLower(text) {
		switch {
		case r >= 'a' && r <= 'z':
			y := int(r - 'a')
			x := mod(inv * (y - b))
			sb.WriteRune(rune('a' + x))
		case unicode.IsDigit(r):
			sb.WriteRune(r)
		}
	}

	return sb.String(), nil
}
