package monotonicstack

type TemperatureIndex struct {
	temparature int
	idx         int
}

func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len(temperatures))
	stack := make([]TemperatureIndex, 0)

	for i, t := range temperatures {

		for len(stack) > 0 && t > stack[len(stack)-1].temparature {
			temperatureIndex := stack[len(stack)-1] // get last element from the stack
			stack = stack[:len(stack)-1]            // pop()
			distance := i - temperatureIndex.idx

			res[temperatureIndex.idx] = distance
		}

		stack = append(stack, TemperatureIndex{
			temparature: t,
			idx:         i,
		})
	}

	return res
}
