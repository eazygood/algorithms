package main

import "fmt"

/*
Given a non-empty, singly linked list with head node head, return a middle node of linked list.

If there are two middle nodes, return the second middle node.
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

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func middleNode(head *ListNode) *ListNode {
	tempForLen := head
	current := head
	len := 0

	for tempForLen != nil {
		len++
		tempForLen = tempForLen.Next
	}

	middle := int(float64(len / 2))
	temp := &ListNode{}
	output := temp
	currentLen := 0

	for current != nil {
		if currentLen == middle {
			temp.Next = current
			temp = temp.Next
		}

		current = current.Next
		currentLen++
	}

	return output.Next

}

func main() {
	// output [3,4,5]
	// output [1,2,3,4,5,6]

	list := &ListNode{1, nil}
	list.Insert(2)
	list.Insert(3)
	list.Insert(4)
	list.Insert(5)

	middleNode(list)
}
