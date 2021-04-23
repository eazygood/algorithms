package main

import (
	"strings"
)

func balancedStringSplit(s string) int {
	res := 0
	rCount := 0
	lCount := 0

	splitted := strings.Split(s, "")

	for i := 0; i < len(splitted); i++ {
		if splitted[i] == "R" {
			rCount += 1
		}

		if splitted[i] == "L" {
			lCount += 1
		}

		if rCount == lCount {
			res += 1
			rCount = 0
			lCount = 0
		}
	}

	return res
}

func main() {
	// 4
	s := "RLRRRLLRLL"

	balancedStringSplit(s)
}
