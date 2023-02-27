package easy

func twoSum(nums []int, target int) []int {
    m := make(map[int]int)
    
    for i, num := range nums {
        found := target - num

        if val, ok := m[found]; ok {
            return []int{i, val}
        }
        
        m[num] = i
    }
    
    return []int{}
}