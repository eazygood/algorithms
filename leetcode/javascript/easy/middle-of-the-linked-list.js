/**
 * Definition for singly-linked list.
 * function ListNode(val, next) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.next = (next===undefined ? null : next)
 * }
 */
/**
 * @param {ListNode} head
 * @return {ListNode}
 * Time O(n)
 * Space O(1)
 */
const middleNode = function(head) {
    let fast =head;
    let slow = head;

    while (fast !== null) {
        fast = fast.next
        if (fast) {
            fast = fast.next
            slow = slow.next
        }
    }

    return slow;
};