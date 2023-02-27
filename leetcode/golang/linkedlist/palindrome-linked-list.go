package main

import "fmt"

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func isPalindrome1(head *ListNode) bool {
	node := head
	data := []int{}
	for node != nil {
		data = append(data, node.Val)
		node = node.Next
	}

	for i, j := 0, len(data)-1; i <= len(data)/2; {
		if data[i] != data[j] {
			return false
		}

		i++
		j--
	}

	return true
}

func isPalindrome2(head *ListNode) bool {
	l := 0

	for p := head; p != nil; p = p.Next {
		l++
	}

	if (l == 0) || (l == 1) {
		return true
	}

	c := make([]int, 10)
	for i, p := 0, head; p != nil; i, p = i+1, p.Next {
		if i >= l/2 {
			c[p.Val] ^= i
		} else {
			c[p.Val] ^= (l - 1 - i)
		}
	}

	nonzeros := 0
	for _, v := range c {
		if v != 0 {
			nonzeros += 1
		}
	}

	return nonzeros == 0 || nonzeros == 1
}

func isPalindrome(head *ListNode) bool {
	slow := head
	fast := head

	// set from middle eg. 1,2,2,1 => 2,1
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	// reverse slow  eg. 2,1 => 1,2
	slow = reverse(slow)

	// compare
	// iteration eg. 1,2,2,1
	// 1 iter. 1 == 1 => true
	// 2 iter. 2 == 2 => true
	// slow has 2 values so result is true
	for slow != nil {

		if head.Val != slow.Val {
			return false
		}

		head = head.Next
		slow = slow.Next
	}

	return true
}

func reverse(node *ListNode) *ListNode {
	var prev *ListNode

	for node != nil {
		tmp := node.Next
		node.Next = prev
		prev = node
		node = tmp
	}

	return prev
}

func main() {

	// output true
	list1 := &ListNode{1, nil}
	list1.Insert(2)
	list1.Insert(2)
	list1.Insert(1)

	isPalindrome2((list1))
}

/* Testing purpose */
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
