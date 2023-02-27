package easy

func guess(n int) int {
	if n > 10 {
		return -1
	}

	if n < 10 {
		return 1
	}

	return 0
}

/**
 * Forward declaration of guess API.
 * @param  num   your guess
 * @return 	     -1 if num is higher than the picked number
 *			      1 if num is lower than the picked number
 *               otherwise return 0
 * func guess(num int) int;
 */

func guessNumber(n int) int {
	low := 0
	high := n

	for low <= high {
		mid := (low + high) / 2

		if guess(mid) == 0 {
			return mid
		}

		if guess(mid) == -1 {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	return low

}
