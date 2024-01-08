package greedy

// greedy algo

func canCompleteCircuit(gas []int, cost []int) int {
	gasSum := sum(gas)
	costSum := sum(cost)

	if gasSum < costSum {
		return -1
	}

	currentGas := 0
	startingIndex := 0

	for i := range gas {
		currentGas = currentGas + (gas[i] - cost[i])

		if currentGas < 0 {
			currentGas = 0
			startingIndex = i + 1
		}
	}

	return startingIndex
}

func sum(v []int) int {
	res := 0
	for _, o := range v {
		res += o
	}

	return res
}
