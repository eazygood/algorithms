package linkedlist

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteMiddle2(head *ListNode) *ListNode {
	prev, slow, fast := head, head, head

	if head.Next == nil {
		return nil
	}

	for fast != nil && fast.Next != nil {
		prev = slow
		slow = slow.Next
		fast = fast.Next.Next
	}

	prev.Next = slow.Next
	slow.Next = nil

	return head
}
