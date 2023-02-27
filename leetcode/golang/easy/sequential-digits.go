package easy

func validMountainArray(arr []int) bool {
    if len(arr) < 3 {
        return false
    }
    
    isIncr := false
    isDecr := false
    
    for i := 0; i < len(arr) - 1; i++ {
        if arr[i] == arr[i+1] {
            return false
        } else if arr[i] < arr[i+1] {
            isIncr = true;
            
            if isDecr {
                return false
            }
        } else {
            isDecr = true
        }
    }
    
    return isIncr && isDecr
}