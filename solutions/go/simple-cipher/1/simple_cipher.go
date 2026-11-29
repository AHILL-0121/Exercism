package cipher

import "strings"

type shift struct {
	distance int
}

type vigenere struct {
	key []int
}

func transform(input string, sign int, shiftAt func(i int) int) string {
	var sb strings.Builder
	i := 0
	for _, r := range input {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		if r < 'a' || r > 'z' {
			continue
		}
		n := (int(r-'a') + sign*shiftAt(i)) % 26
		if n < 0 {
			n += 26
		}
		sb.WriteRune(rune('a' + n))
		i++
	}
	return sb.String()
}

func NewCaesar() Cipher {
	return NewShift(3)
}

func NewShift(distance int) Cipher {
	if distance == 0 || distance < -25 || distance > 25 {
		return nil
	}
	return shift{distance: distance}
}

func (c shift) Encode(input string) string {
	return transform(input, 1, func(int) int { return c.distance })
}

func (c shift) Decode(input string) string {
	return transform(input, -1, func(int) int { return c.distance })
}

func NewVigenere(key string) Cipher {
	if key == "" {
		return nil
	}
	shifts := make([]int, 0, len(key))
	allA := true
	for _, r := range key {
		if r < 'a' || r > 'z' {
			return nil
		}
		if r != 'a' {
			allA = false
		}
		shifts = append(shifts, int(r-'a'))
	}
	if allA {
		return nil
	}
	return vigenere{key: shifts}
}

func (v vigenere) Encode(input string) string {
	return transform(input, 1, func(i int) int { return v.key[i%len(v.key)] })
}

func (v vigenere) Decode(input string) string {
	return transform(input, -1, func(i int) int { return v.key[i%len(v.key)] })
}