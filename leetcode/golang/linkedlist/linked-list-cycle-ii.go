package main

type ListNode struct {
	Val  int
	Next *ListNode
}


/**
 * https://leetcode.com/problems/linked-list-cycle-ii/submissions/
 *
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
 func detectCycle(head *ListNode) *ListNode {
    circular, fast := isCircular(head)
    
    if circular {
        for head != fast {
            head = head.Next
            fast = fast.Next
        }
        
        return head
    }
    
    return nil
}

   func isCircular(head *ListNode) (bool, *ListNode) {
        slow := head
        fast := head
        
        for slow != nil && fast != nil && fast.Next != nil {
            slow = slow.Next
            fast = fast.Next.Next

            if slow == fast {
                return true, slow
            }
        }
        
        return false, slow
    }