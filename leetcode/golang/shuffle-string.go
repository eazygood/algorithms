package main

import (
	"fmt"
	"strings"
)

/*
Given a string s and an integer array indices of the same length.

The string s will be shuffled such that the character at the ith position moves to indices[i] in the shuffled string.

Return the shuffled string.
*/

var s string = "codeleet"
var indices []int = []int{4, 5, 6, 7, 0, 2, 1, 3}

func restoreString(s string, indices []int) string {
	len := len(indices)
	splitedString := strings.Split(s, "")
	shuffledString := ""

	for i := 0; i < len; i++ {
		index := indexOf(i, indices)
		shuffledString = shuffledString + splitedString[index]
	}

	return shuffledString
}

func indexOf(element int, data []int) int {
	for k, v := range data {
		if element == v {
			return k
		}
	}
	return -1 //not found.
}

func restoreStringFastest(s string, indices []int) string {
	l := len(s)
	res := make([]byte, l)
	for i := 0; i < l; i++ {
		res[indices[i]] = s[i]
	}
	return string(res)
}

func main() {
	output := restoreStringFastest(s, indices)
	fmt.Print(output)
}
