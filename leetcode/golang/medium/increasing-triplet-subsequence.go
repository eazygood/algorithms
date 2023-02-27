package medium

import "math"

func increasingTriplet(nums []int) bool {
    lower, middle, higher := math.MaxInt64, math.MaxInt64, math.MaxInt64
    
    lowerChanged, middleChanged, higherChanged := false, false, false
    
    
    for i := 0; i < len(nums); i++ {
        if nums[i] < lower || i == 0 {
            lower = nums[i]
            lowerChanged = true
            continue
        }
        
        if nums[i] > lower && nums[i] < middle {
            middle = nums[i]
            middleChanged = true
            continue;
        }
        
        if nums[i] > middle && nums[i] < higher {
            higher = nums[i]
            higherChanged = true
        }
        
        if lowerChanged && middleChanged && higherChanged {
            return true
        }
    }
    
    if lowerChanged && middleChanged && higherChanged {
            return true
    }
    
    return false
}