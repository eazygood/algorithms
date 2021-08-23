/**
 * Definition for singly-linked list.
 * function ListNode(val) {
 *     this.val = val;
 *     this.next = null;
 * }
 */

/**
 * @param {ListNode} head
 * @return {boolean}
 */
 var hasCycle = function(head) {
    if (!head) {
        return false;
    }
    
        let slow = head.next;
        let fast = head.next;
    
    
    while (slow && slow.next && fast && fast.next && fast.next.next) {
        slow = slow.next;
        fast = fast.next.next
        
        if (slow === fast) {
            return true
        }
        
        // return (node === head)
    }
    
    
    return false
};

/*
Input: head = [3,2,0,-4], pos = 1
Output: true
Explanation: There is a cycle in the linked list, where the tail connects to the 1st node (0-indexed).
*/
