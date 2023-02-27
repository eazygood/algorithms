package medium

func myAtoi(s string) int {
    if len(s) == 0 {
        return 0
    }
    
    sign := 1 // -1 negative
    idx := 0
    val := 0
    
    for len(s) > idx && s[idx] == ' ' {
        idx++
    }
    
    if idx >= len(s) {
        return 0
    }
    
    if v := s[idx]; v == '-' || v == '+' {
        if v == '-' {
            sign = -1
        }
        idx++
    }
    
    
    for {
        if idx == len(s) {
            break;
        }
        
        if isNumericRune(s[idx]) == false {
            return sign * val
        }
        
        val = val * 10 + int(s[idx]) - '0' 
        
        if val > 2147483647 || val < -2147483648 {
            if sign == 1 {
                return 2147483647
            }
            
            return -2147483648
        }
        
        idx++
    }
    
    return sign * val
}


func isNumericRune(x byte) bool {
    return x >= '0' && x <= '9'
}