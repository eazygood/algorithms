package main

import (
	"fmt"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func (L *ListNode) Insert(val int) {
	newNode := &ListNode{val, nil}

	iter := L
	for iter.Next != nil {
		iter = iter.Next
	}

	iter.Next = newNode
}

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func removeElements(head *ListNode, val int) *ListNode {
	previous := &ListNode{}
	current := head
	output := previous

	for current != nil {
		if current.Val == val {
			current = current.Next
		} else {
			previous.Next = current
			previous = previous.Next
			current = current.Next
		}
	}

	previous.Next = nil

	return output.Next
}

func removeElements2(head *ListNode, val int) *ListNode {
	dummy := head
	prev, curr := dummy, head

	for curr != nil {
		if dummy.Val == val {
			dummy = dummy.Next
		}

		next := curr.Next

		if curr.Val == val {
			prev.Next = next
		} else {
			prev = curr
		}

		curr = next
	}

	return dummy
}

func removeElements3(head *ListNode, val int) *ListNode {
	if head == nil {
		return nil
	}

	next := removeElements(head.Next, val)
	if head.Val == val {
		return next
	}

	head.Next = next

	return head
}

func main() {
	list := &ListNode{1, nil}
	list.Insert(1)
	list.Insert(6)
	list.Insert(3)
	list.Insert(4)

	list.Insert(5)
	list.Insert(6)

	node := removeElements(list, 1)

	for node != nil {
		fmt.Println(node.Val)
		node = node.Next
	}
}
