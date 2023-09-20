package easy

import (
	"fmt"
	"strconv"
)

// not me
func countBits(n int) []int {
	s := make([]int, n+1)

	i := 0
	for n+1 != 0 {
		s[i] = s[i>>1] + i%2
		i++
		n--
	}

	return s
}

// myself
func countBits2(n int) []int {
	m := []int{}

	for i := 0; i <= n; i++ {
		b := fmt.Sprintf("%b", i)
		sum := 0
		for j := 0; j < len(b); j++ {
			num, _ := strconv.Atoi(string(b[j]))
			sum += num
		}

		m = append(m, sum)
	}

	return m
}

func sumDigits(number int) int {
	remainder := 0
	sum := 0

	for number != 0 {
		remainder = number % 10
		sum += remainder
		number = number / 10
	}

	return sum
}
