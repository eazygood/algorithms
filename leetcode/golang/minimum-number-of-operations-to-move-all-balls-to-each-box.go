/*
You have n boxes. You are given a binary string boxes of length n, where boxes[i] is '0' if the ith box is empty, and '1' if it contains one ball.

In one operation, you can move one ball from a box to an adjacent box. Box i is adjacent to box j if abs(i - j) == 1. Note that after doing so, there may be more than one ball in some boxes.

Return an array answer of size n, where answer[i] is the minimum number of operations needed to move all the balls to the ith box.

Each answer[i] is calculated considering the initial state of the boxes.
*/

package main

import (
	"strings"
)

var boxesInput string = "001011"

// var boxesInput string = "110"

// Output: [11,8,5,4,3,4]

func minOperations(boxes string) []int {
	boxesLen := len(boxes)
	boxesSplitted := strings.Split(boxes, "")
	operationCount := 0
	operations := make([]int, 0)

	for i := 0; i < boxesLen; i++ {
		for j := i + 1; j < boxesLen; j++ {
			if boxesSplitted[j] == "1" {
				x := Abs(j - i)
				operationCount += int(x)
			}
		}

		for k := 0; k < i; k++ {
			if boxesSplitted[k] == "1" {
				y := Abs(k - i)
				operationCount += int(y)
			}
		}

		operations = append(operations, operationCount)
		operationCount = 0

	}

	return operations
}

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	minOperations(boxesInput)
}
