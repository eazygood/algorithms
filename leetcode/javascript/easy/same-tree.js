/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} p
 * @param {TreeNode} q
 * @return {boolean}
 */
const isSameTree = function(p, q) {
    if (p === null && q === null) {
        return true;
    }

    if (p === null || q === null) {
        return false;
    }

    return q.val === p.val && isSameTree(p.left, q.left) && isSameTree(p.right, q.right);
};

// p = [1,2,3], q = [1,2,3]
const p = new TreeNode(1, new TreeNode(2), new TreeNode(3));
const q = new TreeNode(1, new TreeNode(2), new TreeNode(3));

// p = [1,2], q = [1,null,2]
// const p = new TreeNode(1, new TreeNode(2));
// const q = new TreeNode(1, null, new TreeNode(2));

// isSameTree(p,q);
