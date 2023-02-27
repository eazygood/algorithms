package linkedlist

type ListNode struct {
	Val  int
	Next *ListNode
}

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func deleteDuplicates2(head *ListNode) *ListNode {
	if head == nil {
		return head
	}

	curr := head

	for curr != nil && curr.Next != nil {
		tmp := curr

		for tmp != nil && tmp.Val == curr.Val {
			tmp = tmp.Next
		}

		curr.Next = tmp
		curr = curr.Next
	}

	return head
}

func deleteDuplicates(head *ListNode) *ListNode {
	if head == nil {
		return head
	}

	curr := head

	for curr != nil && curr.Next != nil {
		if curr.Val == curr.Next.Val {
			curr.Next = curr.Next.Next
		} else {
			curr = curr.Next
		}
	}

	return head
}
