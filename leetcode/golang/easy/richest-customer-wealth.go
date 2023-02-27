package easy

func maximumWealth(accounts [][]int) int {
    max := 0
    for _, account := range accounts {
        tmp := 0
        for _, sum := range account {
            tmp += sum
        }
        
        if (tmp > max) {
            max = tmp
        }
    }
    
    return max
}