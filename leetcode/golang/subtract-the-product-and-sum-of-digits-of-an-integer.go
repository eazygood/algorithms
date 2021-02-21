package main

import (
	"strconv"
	"strings"
)

/*
Given an integer number n, return the difference between the product of its digits and the sum of its digits.
*/

func subtractProductAndSum(n int) int {
	str := strings.Split(strconv.Itoa(n), "")
	multiply := 1
	sum := 0

	for _, num := range str {
		toNum, _ := strconv.Atoi(num)

		multiply *= toNum
		sum += toNum
	}

	return multiply - sum
}

func main() {
	subtractProductAndSum(234)
}
