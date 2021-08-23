package main

func getConcatenation(nums []int) []int {
    ans := nums
    
    ans = append(ans, nums...)
    
    return ans
}

func main() {
	nums := []int{1,2,1}

	getConcatenation(nums);
}