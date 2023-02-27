package easy

func isAnagram2(s string, t string) bool {
    sl := len(s)
    tl := len(t)
    
    if sl != tl {
        return false    
    }
    
    
    
    w := make(map[rune]int)
    
    for _, ch := range s {
        if _, ok := w[ch]; !ok {
            w[ch] = 1
            continue;
        }
        
        w[ch]++;
    }
    
    for _, ch := range t {
        if _, ok := w[ch]; !ok {
            
            return false
        }
        
        w[ch]--;
    }
    
    for _, c := range w {
        if c != 0 {
            return false
        }
    }
    
    
    return true
}

func isAnagram(s string, t string) bool {
    sl := len(s)
    tl := len(t)
    
    if sl != tl {
        return false    
    }

    count := make([]int, 26)
    
    for index, _ := range count {
        count[index] = 0
    }
    
    
    for i := 0; i < len(s); i++ {
        count[int(s[i]) - int('a')]++
        count[int(t[i]) - int('a')]--
    }
    
    for _, val := range count {
        if val != 0 {
            return false
        }
    }
    
    
    return true
}