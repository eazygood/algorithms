// const l1 = [2, 4, 3], l2 = [5, 6, 4];
// const l1 = [0], l2 = [0];
// const l1 = [9, 9, 9, 9, 9, 9, 9], l2 = [9, 9, 9, 9]
const l1 = [1,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,1], l2 = [5,6,4]


// class ListNode {
// 	constructor(val, next) {
// 		this.val = (val === undefined ? 0 : val)
// 		this.next = (next === undefined ? null : next)
// 	}
// }

class ListNode {
	constructor(val, next) {
		this.val = (val === undefined ? 0 : val)
		this.next = (next === undefined ? null : next)
	}
}


/**
 * @param {ListNode} l1
 * @param {ListNode} l2
 * @return {ListNode}
 */
const addTwoNumbers = function (l1, l2) {
	// const reverse = arr => arr.map((item, index) => arr[arr.length-1 - index]);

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

	const reverse = (arr) => {
		const rev = []
		for (let i = arr.length - 1; i >= 0; i--) {
			rev.push(arr[i]);
		}

		console.log(rev);

		return rev;
	}

	// test input 
	l1 = convertToLinkedList(l1);
	l2 = convertToLinkedList(l2);

	const reverseDigits = (arr) => BigInt(reverse(linkedListToArray(arr)).join(''));
	const stringResult = (reverseDigits(l1) + reverseDigits(l2)).toString().split('');
	const result = stringResult.map(num => parseInt(num, 10))


	console.log(result)
	return convertToLinkedList(result)
};


addTwoNumbers(l1, l2);