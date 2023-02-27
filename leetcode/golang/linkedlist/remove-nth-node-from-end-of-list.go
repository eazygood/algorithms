package linkedlist

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

type ListNode struct {
	Val int
	Next *ListNode
}

 func removeNthFromEnd2(head *ListNode, n int) *ListNode {
    c := head
    L := 0
    for c != nil {
        c = c.Next
        L++
    }
    
    
    if n > L {
        return nil
    }
    
    if n == 0 {
        return head
    }
    
    if L == 1 && n == 1 {
        return nil
    }
    
    if L == n {
        return head.Next
    }
    
    
    var prev *ListNode
    tmp := head
    
    for i := 0; i < L - n; i++ {
        prev = tmp
        tmp = tmp.Next

    }
    
    prev.Next = tmp.Next
    
    return head
}

func removeNthFromEnd(head *ListNode, n int) *ListNode {   
    curr := head
    
    for i := 0; i < n; i++ {
        curr = curr.Next
    }
    
    if curr == nil {
        return head.Next
    }
    
    tmp := head
    curr = curr.Next
    
    for curr != nil {
        tmp, curr = tmp.Next, curr.Next
    }
    
    tmp.Next = tmp.Next.Next
    
    return head
}