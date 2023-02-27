package medium

var memo = make(map[string]int)

func uniquePaths(m int, n int) int {
    key := string(m) + "-" + string(n)
    if val, ok := memo[key]; ok {
        return val
    }
    
    if m == 1 || n == 1 {
        return 1
    }
    
    
    tmpRes := uniquePaths(m - 1, n) + uniquePaths(m, n - 1)
    
    memo[key] = tmpRes
    
    return tmpRes
}