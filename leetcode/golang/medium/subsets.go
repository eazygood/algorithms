package medium

func subsets(nums []int) [][]int {
    s := Solution{}
    
    return s.Subsets(nums)
}

type Solution struct {
    res [][]int
}

func (s *Solution) Subsets(nums []int) [][]int {
    for l := 1; l <= len(nums); l++ {
        s.helper(nums, l, []int{})   
    }
    
    return append(s.res, []int{})
}


func (s *Solution) helper(nums []int, l int, cur []int) {
    if l == len(cur) {
        cpy := make([]int, l)
        copy(cpy, cur)
        s.res = append(s.res, cpy)
        
        return
    }
    
    for i := 0; i < len(nums); i++ {
        // pick num from candidates
        s.helper(nums[i+1:], l, append(cur, nums[i]))
    }
    
}