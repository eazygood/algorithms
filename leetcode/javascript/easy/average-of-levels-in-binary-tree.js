function TreeNode(val, left, right) {
	this.val = (val === undefined ? 0 : val)
	this.left = (left === undefined ? null : left)
	this.right = (right === undefined ? null : right)
}

	const averageOfLevels = function(root) {
		const ans = [];

		const queue = [];
		queue.push(root);

		while (queue.length != 0) {
			const n = queue.length;
			let sum = 0

			for (let i = 0; i < n; i++) {
				let current = queue.shift();

				sum += current.val;

				if (current.left) {
					queue.push(current.left)
				}

				if (current.right) {
					queue.push(current.right);
				}
			}

			ans.push(sum/n);
		}

		return ans;
	}

const averageOfLevels2 = function(root) {
    const res = new Map();
	let depth = 0;


	traverse(root,res, depth);

	const output = [];
	res.forEach((val) => {
		if (val.length > 0) {
			const total = val.reduce((a,b) => (a + b), 0);
			output.push(total/ val.length)
		}
	});
	

	console.log(output);
    return output;
};

const traverse = (node, res, depth) => {
    if (node) {
		depth++
		if (!res.has(depth)) {
			res.set(depth, []);
		}
		const r = res.get(depth);
		r.push(node.val);

		traverse(node.left, res, depth);
		traverse(node.right, res, depth);
        return res;
    }
}

// const root = new TreeNode(3, new TreeNode(9), new TreeNode(20, new TreeNode(15), new TreeNode(7)))
// [3,1,5,0,2,4,6]
const root = new TreeNode(3, new TreeNode(1, new TreeNode(0), new TreeNode(2)), new TreeNode(5, new TreeNode(4), new TreeNode(6)))

averageOfLevels(root)

