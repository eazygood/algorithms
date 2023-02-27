package medium

import "sort"

// Binary search solution
type Sorted []int

func (s *Sorted) Insert(val int) int {
    idx := sort.SearchInts(*s, val)
    *s = append(*s, 0)
    
    copy((*s)[idx+1:], (*s)[idx:])
    
    (*s)[idx] = val
    
    return idx
}

func (s *Sorted) Remove(val int) {
    idx := sort.SearchInts(*s, val) 
    copy((*s)[idx:], (*s)[idx+1:])
    
    *s = (*s)[:len(*s) - 1]
}

func containsNearbyAlmostDuplicate(nums []int, k int, t int) bool {
    if k == 0 {
        return false
    }
    
    s := &Sorted{}
    
    for i := range nums {
        idx := s.Insert(nums[i])
        
        if (idx > 0 && abs((*s)[idx-1] - nums[i]) <= t) || (idx  < len(*s)-1 &&
            abs((*s)[idx + 1] - nums[i]) <= t) {
            return true
        }
        
        if  i >= k {
            s.Remove(nums[i-k])
        }
    }
    
    return false
}

func abs(i int) int {
    if i >= 0 {
        return i
    }
    return -i
}

// Bucket sort solution

func containsNearbyAlmostDuplicate2(nums []int, k int, t int) bool {
    buckets := make(map[int]int)
    
    for i, num := range nums {
        if i > k {
            delete(buckets,  bucket(nums[i-k-1], t))
        }
        
        bkt := bucket(nums[i], t)
        
        if _, ok := buckets[bkt]; ok {
            return true
        }
        
        
        if val, ok := buckets[bkt-1]; ok && num-val <= t {
            return true
        }
        
        if val, ok := buckets[bkt+1]; ok && val - num <= t {
            return true
        }
        
        buckets[bkt] = num 
    }
    
    return false
}

func bucket(num, t int) int {
    if t == 0 || num == 0 {
        return num
    }
    
    if num > 0 {
        return num / (t + 1)
    }
    
    return num / t - 1
}
