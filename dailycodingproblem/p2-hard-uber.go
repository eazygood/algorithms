package main

import (
	"fmt"
	"sort"
)

/*
This problem was asked by Uber.

Given an array of integers, return a new array such that each element at index i
of the new array is the product of all the numbers in the original array except
the one at i.

For example, if our input was [1, 2, 3, 4, 5], the expected output would be [120, 60, 40, 30, 24].
If our input was [3, 2, 1], the expected output would be [2, 3, 6].
*/

func calculateProduct(list []int) []int {
	n := len(list)

	if n < 1 {
		return list
	}

	memo := make(map[int]int)

	sort.Ints(list)
	calc(list, memo)
	calcRec(0, 1, list, memo)
	sort.Slice(list, func(i, j int) bool {
		return list[i] > list[j]
	})

	calcRec(0, 1, list, memo)

	var res []int

	for _, v := range memo {
		res = append(res, v)
	}
	
	sort.Ints(res)

	res = res[(len(memo) - n):]

	fmt.Println(res)


	return []int{1}
}

func calcRec(start int, skip int, list []int, memo map[int]int) {
	if start > len(list) -1 {
		return
	}


	list2 := list
	list2 = list2[skip:]

	v := list[start]

	for _, num := range list2 {
		v = v * num
	}

	// fmt.Println(list2, start, skip, list[start], v)


	if _, ok := memo[v]; !ok {
		memo[v] = v
	}

	skip++

	if (skip > len(list) - 1 ) {
		start = start + 1
		skip = start + 1
	}

	calcRec(start, skip, list, memo)
}

func calc(list []int, memo map[int]int) {

	// itereate over list and multiply on i + n value from the list
	for i, num := range list {
		for j := i + 1; j < len(list); j++ {
			v := num * list[j]
			if _, ok := memo[v]; ok {
				continue;
			} else {
				memo[v] = v
			}
		}
	}

	return
}

func main() {
	t1 := []int{1,2,3,4,5}
	t2 := []int{3,2,1}


	calculateProduct(t1)
	calculateProduct(t2)
}