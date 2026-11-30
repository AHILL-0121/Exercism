package squareroot

import "errors"

func SquareRoot(number int) (int, error) {
	if number < 1 {
		return 0, errors.New("number must be a positive whole number")
	}

	low, high := 1, number
	for low <= high {
		mid := low + (high-low)/2
		square := mid * mid
		switch {
		case square == number:
			return mid, nil
		case square < number:
			low = mid + 1
		default:
			high = mid - 1
		}
	}
	return 0, errors.New("number is not a perfect square")
}