package easy


func minCostClimbingStairs1(cost []int) int {
    prev1, prev2 := cost[0], cost[1]
    
    for i := 2; i < len(cost); i++ {
        prev1, prev2 = prev2, min(prev2 + cost[i], prev1 + cost[i])
    }
    
    return min(prev1, prev2)
    
}

func minCostClimbingStairs(cost []int) int {
    a, b := 0, 0
    
    for i := 2; i <= len(cost); i++ {
        a, b = b, min(cost[i-2] + a, cost[i-1] + b)
    }
    
    return b
    
}



func min(a, b int) int {
    if a < b {
        return a
    }
    
    return b
}