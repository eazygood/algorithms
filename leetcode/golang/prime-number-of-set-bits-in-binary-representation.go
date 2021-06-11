package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func countPrimeSetBits(left int, right int) int {
	res := 0

	getBitsCount := func(nums []string) int {
		count := 0
		for i := 0; i < len(nums); i++ {
			if nums[i] == "1" {
				count++
			}
		}

		return count
	}

	isPrime := func(num int) bool {

		for i := 2; i <= int(math.Floor(math.Sqrt(float64(num)))); i++ {
			if num%i == 0 {
				return false
			}
		}

		return num > 1
	}

	for i := left; i <= right; i++ {
		bin := strconv.FormatInt(int64(i), 2)
		binArr := strings.Split(bin, "")
		bitsCount := getBitsCount(binArr)

		if isPrime(bitsCount) {
			res++
		}

	}

	return res
}

func main() {
	a := countPrimeSetBits(567, 607)
	// a := countPrimeSetBits(10, 15)
	fmt.Print(a)
}
