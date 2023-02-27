package easy

func countBits2(n int) []int {
    var sl = make([]int, n + 1)

    i := 0
    for n + 1 != 0 {
        if i == 0 {
            sl[i] = 0
        } else {
            num := i >> 1 // i / 2
            
            if i % 2 == 0 {
                sl[i] = sl[num]
            } else {
                sl[i] = 1 + sl[num]
            }
        }
        
        i++
        n--
    }
    
    
    return sl
}

func countBits(n int) []int {
    var sl = make([]int, n + 1)

    i := 0
    for n + 1 != 0 {
        sl[i] = sl[i>>1] + i % 2
        
        i++
        n--
    }
    
    
    return sl
}