/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */

function TreeNode(val, left, right) {
	this.val = (val === undefined ? 0 : val)
	this.left = (left === undefined ? null : left)
	this.right = (right === undefined ? null : right)
}

/**
 * @param {number[]} nums
 * @return {TreeNode}
 */
var constructMaximumBinaryTree = function (nums) {
	// const tree = new TreeNode()

	// findLargestNum(nums, tree)
	const tree = findLargestNum2(0, nums.length)
	console.log(tree);

	return tree;
};

// O(n) - slow ~80%
function findLargestNum(nums, tree) {
	if (nums.length < 1) {
		return tree;
	}

	const largest = Math.max(...nums);

	tree.val = largest

	const index = nums.indexOf(largest);
	const left = nums.slice(0, index);
	const right = nums.slice(index+1, nums.length);

	if (left.length > 0) {
        tree.left = new TreeNode();
		findLargestNum(left, tree.left)
	}

	if (right.length > 0) {
        tree.right = new TreeNode();
		findLargestNum(right, tree.right)
	}
}

// fast
function findLargestNum2(left, right) {
	let maxIndex = left;

	for (let i = maxIndex; i < right; i++){
		if (nums[i] > nums[maxIndex]) {
			maxIndex = i
		}
	}

	let rootNode =  new TreeNode(nums[maxIndex]);
	rootNode.left = left >= maxIndex ? null : findLargestNum2(left, maxIndex);
	rootNode.right = right <= maxIndex + 1 ? null : findLargestNum2(maxIndex + 1, right);

	return rootNode;
}


const nums = [3,2,1,6,0,5];

constructMaximumBinaryTree(nums);