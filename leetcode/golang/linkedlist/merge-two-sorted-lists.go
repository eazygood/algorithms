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
func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil {
		return list2
	}

	if list2 == nil {
		return list1
	}

	if list1.Val < list2.Val {
		list1.Next = mergeTwoLists(list1.Next, list2)
		return list1
	} else {
		list2.Next = mergeTwoLists(list1, list2.Next)
		return list2
	}
}

func mergeTwoLists2(list1 *ListNode, list2 *ListNode) *ListNode {
	dummy := &ListNode{Val: -1}
	head := dummy

	for list1 != nil && list2 != nil {
		if list1.Val > list2.Val {
			dummy.Next = list2
			list2 = list2.Next
		} else {
			dummy.Next = list1
			list1 = list1.Next
		}

		dummy = dummy.Next
	}

	if list1 != nil {
		dummy.Next = list1
	} else {
		dummy.Next = list2
	}

	return head.Next
}
