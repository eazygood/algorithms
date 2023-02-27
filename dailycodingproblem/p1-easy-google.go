package main

import "fmt"

/*
Given a list of numbers and a number k, return whether any two numbers from the list add up to k.

For example, given [10, 15, 3, 7] and k of 17, return true since 10 + 7 is 17.
*/

func addUp(list []int, k int) bool {
	for i, num := range list {
		if num == k {
			return true
		}

		for i := i + 1; i < len(list); i++ {
			if (num + list[i] == k) {
				return true;
			}
		}
	}

	return false
}

func main() {
	fmt.Println(addUp([]int{10,15,3,7}, 17))
	fmt.Println(addUp([]int{10,15,3,7}, 18))
	fmt.Println(addUp([]int{10,15,3,7}, 20))
}