package main

func numOfSubarrays2(arr []int, k int, threshold int) int {
	left := 0
	right := 0

	sum := 0
	count := 0

	for right <= len(arr)-1 {
		diff := right - left

		if diff == k {
			avg := sum / k

			if avg >= threshold {
				count++
			}

			sum -= arr[left]
			left++
		} else {
			sum += arr[right]
			right++
		}
	}

	avg := sum / k

	if avg >= threshold {
		count++
	}

	return count
}

func numOfSubarrays(arr []int, k int, threshold int) int {
	if arr == nil || len(arr) == 0 {
		return 0
	}

	sum := 0
	count := 0
	product := k * threshold

	for i, val := range arr {
		sum += val
		if i >= k-1 {
			if sum >= product {
				count++
			}

			sum -= arr[i-k+1]
		}
	}
	return count
}

/*
Input: arr = [2,2,2,2,5,5,5,8], k = 3, threshold = 4
Output: 3
Explanation: Sub-arrays [2,5,5],[5,5,5] and [5,5,8] have averages 4, 5 and 6 respectively. All other sub-arrays of size 3 have averages less than 4 (the threshold).
*/
