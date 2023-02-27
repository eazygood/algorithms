package easy

type NumArray struct {
	sum []int
}

func Constructor(nums []int) NumArray {
	sum := make([]int, len(nums))

	for i := 0; i < len(nums); i++ {
		if i == 0 {
			sum[i] = nums[i]
		} else {
			sum[i] = sum[i-1] + nums[i]
		}
	}

	return NumArray{sum}
}

func (this *NumArray) SumRange(left int, right int) int {
	if left == 0 {
		return this.sum[right]
	}

	return this.sum[right] - this.sum[left-1]
}

// type NumArray struct {
//     nums []int
//     memo map[string]int
// }

// func Constructor(nums []int) NumArray {
//     return NumArray{nums: nums, memo: make(map[string]int, len(nums))}
// }

// func (this *NumArray) SumRange(left int, right int) int {
//     sum := 0
//     key := fmt.Sprintf("%d-%d", left, right)
//     if _, ok := this.memo[key]; ok {
//         return this.memo[key]
//     }

//     for i := left; i <= right; i++ {
//         sum += this.nums[i]
//     }

//     this.memo[key] = sum

//     return sum
// }

/**
 * Your NumArray object will be instantiated and called as such:
 * obj := Constructor(nums);
 * param_1 := obj.SumRange(left,right);
 */
