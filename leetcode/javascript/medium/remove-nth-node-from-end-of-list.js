/**
 * Definition for singly-linked list.
 * function ListNode(val, next) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.next = (next===undefined ? null : next)
 * }
 */
/**
 * @param {ListNode} head
 * @param {number} n
 * @return {ListNode}
 * 
 * Time O(n)
 * Space O(n)
 */
const removeNthFromEnd = function(head, n) {
	let dummy = new ListNode(0, head);
	let left = dummy;
	let right = head;

	while (n > 0 && right) {
		right = right.next
		n -= 1;
	}

	while (right) {
		left = left.next;
		right = right.next
	}

	// delete
	left.next = left.next.next;
	// l
	// 1 -> 2-> 3 => 1 -> 3;
	return dummy.next
};