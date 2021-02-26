package main

import (
	"fmt"
	"math"
)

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
func getDecimalValue(head *ListNode) int {
	traverse := head
	current := head
	len := 0
	output := 0

	for traverse != nil {
		len++
		traverse = traverse.Next
	}

	for current != nil {
		output += current.Val * int(math.Pow(float64(2), float64(len-1)))
		len--
		current = current.Next
	}

	return output
}

func main() {
	list := &ListNode{1, nil}
	list.Insert(0)
	list.Insert(1)

	getDecimalValue(list)
}
