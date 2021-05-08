package main

func xorOperation(n int, start int) int {
	output := 0
	for i := 0; i < n; i++ {
		output ^= start + 2*i

	}

	return output
}

func main() {
	//nums[i] = start + 2*i
	n, start := 5, 0

	xorOperation(n, start)
}
