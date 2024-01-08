package greedy

func jump(nums []int) int {
	farthestJump := 0
	currentJump := 0
	jumps := 0

	for i := 0; i < len(nums)-1; i++ {
		farthestJump = max(farthestJump, nums[i]+i)

		if i == currentJump {
			currentJump = farthestJump
			jumps++
		}
	}

	return jumps
}
