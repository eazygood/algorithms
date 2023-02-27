package easy

func isBadVersion(n int) bool {
	if n == 10 {
		return true
	} else {
		return false
	}
}

/**
 * Forward declaration of isBadVersion API.
 * @param   version   your guess about first bad version
 * @return 	 	      true if current version is bad
 *			          false if current version is good
 * func isBadVersion(version int) bool;
 */

// brute force
func firstBadVersion2(n int) int {
	prev := 1
	for i := n; i > 0; i-- {
		if isBadVersion(i) {
			prev = i
		} else {
			break
		}
	}

	return prev

}

func firstBadVersion(n int) int {
	left := 0
	right := n

	for left <= right {
		mid := (left + right) / 2

		if isBadVersion(mid) {
			right = mid - 1

		} else {
			left = mid + 1
		}

	}

	return left
}
