/**
 * Definition for singly-linked list.
 * function ListNode(val, next) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.next = (next===undefined ? null : next)
 * }
 */
/**
 * @param {ListNode} list1
 * @param {ListNode} list2
 * @return {ListNode}
 * Time O(m+n)
 * Space O(1)
 */
const mergeTwoLists = function(list1, list2) {
    const head = new ListNode(0, null);
    let prev = head;
    
    while (list1 !== null && list2 !== null) {
        if (list1.val <= list2.val) {
            prev.next = list1;
            list1 = list1.next
        }else {
            prev.next =list2;
            list2 = list2.next
        }

        prev = prev.next
    }

    prev.next = list1 || list2

    return head.next;
};