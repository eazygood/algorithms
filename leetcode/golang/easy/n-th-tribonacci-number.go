package easy

var memo = make(map[int]int)

func tribonacci(n int) int {
    if _, ok := memo[n]; ok {
        return memo[n]
    }
    
    if n < 1 {
        return 0
    }
    
    if n > 0 && n < 2 {
        return 1
    }
    
    memo[n] = tribonacci(n - 1) + tribonacci(n - 2) + tribonacci(n - 3)
    

    return memo[n]
}