package main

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
func partition(head *ListNode, x int) *ListNode {
	if head == nil {
		return nil
	}
	// nodes that less than node with x value comes before it

	leftHead := &ListNode{}
	rightHead := &ListNode{}

	// create pointers
	left := leftHead
	right := rightHead

	for head != nil {
		if head.Val < x {
			left.Next = &ListNode{Val: head.Val}
			left = left.Next
		} else {
			right.Next = &ListNode{Val: head.Val}
			right = right.Next
		}

		head = head.Next
	}

	// merging list
	left.Next = rightHead.Next

	return leftHead.Next
}

func main() {
	list := &ListNode{1, nil}
	list.Insert(4)
	list.Insert(3)
	list.Insert(2)
	list.Insert(5)
	list.Insert(2)

	// output: [1,2,2,4,3,5]
	partition(list, 3)
}
