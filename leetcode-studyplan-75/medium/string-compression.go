package medium

import "strconv"

// almost me
func compress(chars []byte) int {
	index := 0
	slow := 0

	for slow < len(chars) {
		fast := slow
		for fast < len(chars) && chars[fast] == chars[slow] {
			fast++
		}

		chars[index] = chars[slow]
		index++

		if fast-slow > 1 {
			count := fast - slow

			for _, val := range strconv.Itoa(count) {
				chars[index] = byte(val)
				index++
			}
		}

		slow = fast
	}

	return index
}
