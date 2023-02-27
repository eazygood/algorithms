package easy

func containsNearbyDuplicate(nums []int, k int) bool {
    cache := make(map[int]int)
    
    for i, v := range nums {
        if j, ok := cache[v]; ok && (i - j) <= k {
            return true
        }
        
        cache[v] = i
    }
    
    return false
}