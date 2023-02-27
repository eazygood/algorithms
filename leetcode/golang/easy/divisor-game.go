package easy

var dp = make(map[int]bool, 1001)

func divisorGame(n int) bool {
    
    for i := 1; i <= n ; i++ {
        for j := 1; j < i; j++ {
            if  i % j == 0 {
                if ok := dp[i - j]; !ok {
                    dp[i] = true;
                    break;
                }
            }
        }
    }
    
    
    return dp[n]
}

func divisorGame1(n int) bool {
    if n % 2 == 1 {
        return false
    } 
    
    return true
}