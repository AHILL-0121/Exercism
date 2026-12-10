package binarysearch

func SearchInts(list []int, key int) int {
	low, high := 0, len(list)-1

	for low <= high {
		mid := low + (high-low)/2

		switch {
		case list[mid] == key:
			return mid
		case list[mid] < key:
			low = mid + 1
		default:
			high = mid - 1
		}
	}

	return -1
}