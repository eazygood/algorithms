package main

func createTargetArray(nums []int, index []int) []int {
	res := []int{0}

	for i, j := range index {
		res = append(res[:j+1], res[j:]...)
		res[j] = nums[i]
	}

	return res[:len(res)-1]
}

// with compy
func createTargetArray2(nums []int, index []int) []int {
	n := len(nums)
	res := make([]int, n)

	for i, ind := range index {
		copy(res[ind+1:n], res[ind:n-1])
		res[ind] = nums[i]
	}

	return res
}

func main() {
	// output [0,4,1,3,2]
	nums := []int{0, 1, 2, 3, 4}
	index := []int{0, 1, 2, 2, 1}

	createTargetArray2(nums, index)
}
