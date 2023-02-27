package easy

func majorityElement(nums []int) int {
    l := len(nums)

    var mp = make(map[int]int)

    
    for _, num := range nums {
        if _, ok := mp[num]; !ok {
            mp[num] = 1
        } else {
            mp[num] = mp[num] + 1
        }
    }
    
    
    res := 0
    for n, count := range mp {
        
        if count > l / 2 {
            res = n
        }
    }
    
    return res
}