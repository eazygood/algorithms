/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} root
 * @return {string[]}
 */
const binaryTreePaths = function(root) {
    let res = [];
    const dfs = (node, cur) => {
        if (!node) {
            return;
        }

        if (!node.left && !node.right) {
            res.push(cur + node.val)
            return;
        }


        dfs(node.left, cur + node.val + "->")
        dfs(node.right, cur + node.val + "->")
    }

    dfs(root, "");

    return res
};