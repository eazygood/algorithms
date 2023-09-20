package linkedlist

type ListNode struct {
	Val  int
	Next *ListNode
}

// not me
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func pairSum(head *ListNode) int {
	res := 0

	if head == nil {
		return res
	}

	slow := head
	fast := head
	var prev *ListNode

	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		tmp := slow.Next

		slow.Next = prev
		prev = slow
		slow = tmp
	}

	for slow != nil {
		res = max(res, prev.Val+slow.Val)
		prev = prev.Next
		slow = slow.Next
	}

	return res
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}
