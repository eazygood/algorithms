package easy

func mySqrt(x int) int {
    // if X lower than 0 retun X
    if x < 1 {
        return x
    }
    
    // current number
    num := 1
    
    // previous number
    prev := 1
    
    // loop until X is bigger than current number NUM
    for x >= num {
        // find square number 
        n := num * num 
        
        // if square number is the same as X return current number
        if n == x {
            return num
        }
        
        
        // if square number lower than X retunr previous number
        if n > x {
            return prev
        }
        

        // set previous number
        pre = num
        
        // increament current number by 1
        num = num + 1
    }

    
    // return -1 if nothing was found
    return -1
}


func recSubs(x, i, count int) int {
    n := x - i
    
    if n < 1 {
        return count
    }
    
    odd := i + 2
    count = count + 1
    

    return recSubs(n, odd, count)
}