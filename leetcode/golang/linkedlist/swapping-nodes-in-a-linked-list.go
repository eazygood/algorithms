package main

import "fmt"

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

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func swapNodes(head *ListNode, k int) *ListNode {
	first := head
	second := head

	for i := 1; i < k; i++ {
		second = second.Next
	}

	firstKth := second

	for second.Next != nil {
		first = first.Next
		second = second.Next
	}

	secondKth := first

	firstKth.Val, secondKth.Val = secondKth.Val, firstKth.Val

	return head
}

func main() {
	/*
		input:
		[0,1,2,3,4,5]
		3
		4
		[1000000,1000001,1000002]

		output:
		[0,1,2,1000000,1000001,1000002,5]
	*/

	// swap 2
	// list1 := &ListNode{1, nil}
	// list1.Insert(2)
	// list1.Insert(3)
	// list1.Insert(4)
	// list1.Insert(5)

	// swap 1
	// list1 := &ListNode{1, nil}
	// list1.Insert(2)

	// swap 1
	// list1 := &ListNode{1, nil}
	// list1.Insert(2)

	// swap 2
	list1 := &ListNode{100, nil}
	list1.Insert(90)

	swapNodes(list1, 2)
}
