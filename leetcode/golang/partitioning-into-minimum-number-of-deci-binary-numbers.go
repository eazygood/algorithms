package main

const MaxInt = int(^uint(0) >> 1)
const MinInt = -MaxInt - 1

func minPartitions(n string) int {
	m := MinInt

	for _, val := range n {
		temp := int(val - '0')

		if temp > m {
			m = temp
		}
	}

	return 1
}

func main() {
	// n = "32" :output:3
	n := "82734" // output: 8
	minPartitions(n)
}
