package medium

func rob(nums []int) int {
    if len(nums) == 1 {
        return nums[0]    
    }
    
    a := max(helper(nums[:len(nums)-1]), helper(nums[1:])) 
    
    return a
}

func helper(nums []int) int {
    rob1 := 0
    rob2 := 0
    
    for _, i := range nums {
        tmp := max(rob1 + i, rob2)
        rob1 = rob2
        rob2 = tmp
    }
    
    return rob2
}


func max (a, b int) int {
    if a > b {
        return a
    }
    
    return b
}


