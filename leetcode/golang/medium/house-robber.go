package medium

func rob(nums []int) int {
    var memo = make(map[int]int)
    b := stealFromHouse(0, nums, memo)
    
    
    return b
}

func rob2(nums []int) int {
    prevMax := 0 
    currMax := 0
    
    for i := 0; i < len(nums); i++ {
        tmp := currMax
        
        if prevMax + nums[i] > currMax {
            currMax = prevMax + nums[i]
        }
        
        prevMax = tmp
    }
    
    return currMax
}

func stealFromHouse(idx int, nums []int, memo map[int]int) int {
    if val, ok := memo[idx]; ok {
        return val    
    }
    
    l := len(nums)
    
    if idx >= l {
        return 0;
    }
    
    
     memo[idx] = max(nums[idx] + stealFromHouse(idx + 2, nums, memo), stealFromHouse(idx + 1, nums, memo))
    
    return memo[idx]
}

func max (a, b int) int {
    if a < b {
        return b
    }
    
    return a
}