package main

import "fmt"

func main() {
	input := []int{5, 7, 7, 8, 8, 10}
	target := 8

	res3 := searchRange3(input, target)

	fmt.Println(res3)
}

func searchRange2(nums []int, target int) []int {
	res := []int{}
	for i, num := range nums {
		if num == target {
			res = append(res, i)
		}
	}

	if len(res) > 0 {
		return []int{res[0], res[len(res)-1]}
	}

	return []int{-1, -1}
}

func searchRange(nums []int, target int) []int {
	minIdx := binarySearch(nums, target, true)

	if minIdx != -1 {
		maxIdx := binarySearch(nums, target, false)

		return []int{minIdx, maxIdx}
	}

	return []int{-1, -1}
}

func binarySearch(nums []int, target int, isFindingMin bool) int {
	res := -1

	left, right := 0, len(nums)-1

	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] == target {
			if res == -1. {
				res = mid
			} else {
				if isFindingMin {
					if mid < res {
						res = mid
					}
				} else {
					if mid > res {
						res = mid
					}
				}
			}

			if isFindingMin {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else if nums[mid] > target {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return res
}

func searchRange3(nums []int, target int) []int {
	if len(nums) == 0 {
		return []int{-1, -1}
	}

	return []int{binaryLeft(nums, target), binaryRight(nums, target)}
}

func binaryLeft(nums []int, target int) int {
	left, right := 0, len(nums)-1

	for left < right {
		mid := (right + left) / 2
		if nums[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}

	if nums[left] == target {
		return left
	}

	return -1
}

func binaryRight(nums []int, target int) int {
	left, right := 0, len(nums)-1

	for left < right {
		mid := (right+left)/2 + 1
		if nums[mid] > target {
			right = mid - 1
		} else {
			left = mid
		}
	}

	if nums[left] == target {
		return left
	}

	return -1
}
