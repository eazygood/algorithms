package medium

// not me
func asteroidCollision(asteroids []int) []int {
	stack := make([]int, 0)

	for i := 0; i < len(asteroids); i++ {
		cur := asteroids[i]
		curPos := cur > 0

		smashed := false
		for len(stack) > 0 {
			// peek
			lastIdx := len(stack) - 1
			top := stack[lastIdx]
			topPos := top > 0

			if topPos && !curPos {
				if abs(top) > abs(cur) {
					smashed = true
					break
				} else if abs(top) < abs(cur) {
					//pop
					stack = stack[:lastIdx]
					continue
				} else {
					//equal
					//pop
					stack = stack[:lastIdx]
					smashed = true
					break
				}
			} else {
				break
			}
		}
		if !smashed {
			//push
			stack = append(stack, cur)
		}
	}

	return stack
}

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}
