package easy

import "sort"

func missingNumberMine(nums []int) int {

	mp := make(map[int]bool, len(nums))
	counter := 0

	for _, n := range nums {
		if _, ok := mp[n]; !ok {
			mp[n] = true
		} else {
			mp[n] = false
		}

		counter++
	}

	for i := 0; i <= counter; i++ {
		if _, ok := mp[i]; !ok {
			return i
		}
	}

	return -1
}

func missingNumber(nums []int) int {
	var arrSum, allSum int

	for i := 0; i < len(nums); i++ {
		arrSum += nums[i]
		allSum += i
	}

	return (allSum + len(nums)) - arrSum
}

/*

Using XOR property 1^1 =0 we can get missing number.

1^2^3^1^3= 2 - missing number

Index (i) is one part of that property, value from array second part. So, if all elements are in place in result we get 0, if we missing something we get that numer

*/

func missingNumberXOR(nums []int) int {
	res := 0

	for i := 0; i < len(nums); i++ {
		res = res ^ (i + 1) ^ nums[i]
	}

	return res
}

func missingNumber5(nums []int) int {
	n := len(nums)
	var current, total int

	for i := 0; i < n+1; i++ {
		total += i

		if i < n {
			current += nums[i]
		}
	}

	return total - current
}

func missingNumber4(nums []int) int {
	sort.Ints(nums)

	for i := 0; i < len(nums); i++ {
		if i != nums[i] {
			return i
		}
	}

	return len(nums)
}

func missingNumber3(nums []int) int {
	mp := make(map[int]bool, len(nums))
	sort.Ints(nums)

	for i := 0; i < len(nums); i++ {
		mp[nums[i]] = true

		if _, ok := mp[i]; !ok {
			return i
		}
	}

	return len(nums)
}

func missingNumber2(nums []int) int {
	mp := make(map[int]bool, len(nums))

	for i := 0; i < len(nums); i++ {
		mp[nums[i]] = true
	}

	for i := 0; i < len(nums); i++ {
		if _, ok := mp[i]; !ok {
			return i
		}
	}

	return len(nums)
}
