package main

import (
	"fmt"
)

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

type ListNode struct {
	Val  int
	Next *ListNode
}

func (L *ListNode) Insert(val int) {
	newListNode := &ListNode{val, nil}

	iter := L

	for iter.Next != nil {
		iter = iter.Next
	}

	iter.Next = newListNode
}

func (L *ListNode) PrintNode() {
	iter := L
	for iter != nil {
		fmt.Println(iter.Val)
		iter = iter.Next
	}
}

func (L *ListNode) Search(val int) int {
	iter := L

	for iter != nil {
		if iter.Val == val {
			return 1
		}
	}

	return -1
}

func min(a, b int) int {
	if a <= b {
		return a
	}
	return b
}

func hasValue(list *ListNode, val int) bool {
	iter := list

	for iter != nil {
		if iter.Val == val {
			return true
		}
		iter = iter.Next
	}

	return false
}

func numComponents(head *ListNode, G []int) int {
	if head.Next == nil {
		return 1
	}

	iter := head
	output := 0

	newG := make(map[int]int, 0)
	for _, val := range G {
		newG[val] = 0
	}
	fmt.Print(newG)

	for iter != nil {
		_, isset := newG[iter.Val]

		if isset {
			if iter.Next == nil {
				output++
			} else {
				_, isset := newG[iter.Next.Val]
				if !isset {
					output++
				}
			}
		}

		iter = iter.Next
	}

	fmt.Print(output)

	return output
}

func main() {
	//head: 0->1->2->3

	// [0,1,2] <- failed
	// [0,2] <- failed
	// list := ListNode{0, nil}
	// list.Insert(1)
	// list.Insert(2)
	// list.Insert(3)
	// list.Insert(4)
	// G := []int{0, 3, 1, 4}

	// list := ListNode{0, nil}
	// list.Insert(1)
	// list.Insert(2)
	// G := []int{0, 2}

	// [1,2,0,4,3]
	// [3,4,0,2,1]

	// list := ListNode{1, nil}
	// list.Insert(2)
	// list.Insert(0)
	// list.Insert(4)
	// list.Insert(3)

	// G := []int{3, 4, 0, 2, 1}

	// [0]
	// [0]

	list := ListNode{0, nil}
	G := []int{0}

	numComponents(&list, G)
}
