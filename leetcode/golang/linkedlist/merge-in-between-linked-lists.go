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
func mergeInBetween(list1 *ListNode, a int, b int, list2 *ListNode) *ListNode {
	current := list1
	startRef := list1
	endRef := list1

	for a-1 > 0 {
		startRef = startRef.Next
		a--
	}

	for b+1 > 0 {
		endRef = endRef.Next
		b--
	}

	startRef.Next = list2
	current = list2

	for current.Next != nil {
		current = current.Next
	}

	current.Next = endRef

	return list1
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

	list1 := &ListNode{0, nil}
	list1.Insert(1)
	list1.Insert(2)
	list1.Insert(3)
	list1.Insert(4)
	list1.Insert(5)

	list2 := &ListNode{1000000, nil}
	list2.Insert(1000001)
	list2.Insert(1000002)

	mergeInBetween(list1, 3, 4, list2)
}
