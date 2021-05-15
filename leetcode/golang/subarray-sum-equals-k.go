package main

import "fmt"

func subarraySum(nums []int, k int) int {
	res := 0
	sum := 0

	newMap := make(map[int]int)
	newMap[0] = 1

	fmt.Print(newMap)
	for i := 0; i < len(nums); i++ {
		sum += nums[i]
		_, ok := newMap[sum-k]

		if ok {
			res += newMap[sum-k]
		}

		_, ok = newMap[sum]

		if ok {
			newMap[sum] = newMap[sum] + 1
		} else {
			newMap[sum] = 1
		}

	}

	fmt.Print(res)

	return res
}

func main() {
	nums := []int{10, 2, -2, -20, 10}
	k := -10

	subarraySum(nums, k)
}
