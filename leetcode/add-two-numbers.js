// let l1 = [2, 4, 3], l2 = [5, 6, 4];
// let l1 = [0], l2 = [0];
// let l1 = [9, 9, 9, 9, 9, 9, 9], l2 = [9, 9, 9, 9]
let l1 = [1,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,1], l2 = [5,6,4]

class ListNode {
	constructor(val, next) {
		this.val = (val === undefined ? 0 : val)
		this.next = (next === undefined ? null : next)
	}
}

const convertToLinkedList = (arr) => arr.reduce((acc, cur) => {
	if (acc === null) {
		acc = new ListNode(cur)
	} else {
		acc = new ListNode(cur, acc)
	}

	return acc
}, null)

const linkedListToArray = (arr) => {
	const toArr = [arr.val];

	while (arr.next !== null) {
		arr = arr.next;
		toArr.push(arr.val);
	}

	return toArr;
}

/**
 * @param {ListNode} l1
 * @param {ListNode} l2
 * @return {ListNode}
 */
const addTwoNumbers = function (l1, l2) {
	let list = new ListNode(0);
	let currentNode = list;
	let sum = 0;

	while (l1 || l2 || sum > 0) {
		if (l1) {
			sum += l1.val;
			l1 = l1.next;
		}

		if (l2) {
			sum += l2.val;
			l2 = l2.next;
		}

		let carry = Math.floor(sum / 10);
		sum = sum % 10;

		currentNode.next = new ListNode(sum)
		currentNode = currentNode.next

		sum = carry;
		carry = 0;
	}

	return list.next;
};


l1 = convertToLinkedList(l1);
l2 = convertToLinkedList(l2);

addTwoNumbers(l1, l2);