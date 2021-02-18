package main

import "fmt"

var num int = 0
var steps int = 0

func isEven(num int) bool {
	return num%2 == 0
}

func isOdd(num int) bool {
	return !isEven(num)
}

func numberOfSteps(num int) int {
	return getNumberOfSteps(num, 0)
}

func getNumberOfSteps(num int, steps int) int {
	if num == 0 {
		return steps
	}

	if isEven(num) {
		num = num / 2
		steps = steps + 1
	}

	if isOdd(num) {
		num = num - 1
		steps = steps + 1
	}

	return getNumberOfSteps(num, steps)
}

func main() {
	output := numberOfSteps(num)
	fmt.Print(output)
}
