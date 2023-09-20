package medium

// sam
func moveZeroes(nums []int) {
	slow := 0
	fast := 1

	for fast < len(nums) {
		z1 := nums[slow]
		val := nums[fast]

		if z1 == 0 && val != 0 {
			nums[slow], nums[fast] = nums[fast], nums[slow]
			slow += 1
			fast = slow + 1
			continue
		}

		if z1 != 0 {
			slow++
		}

		fast++
	}
}
