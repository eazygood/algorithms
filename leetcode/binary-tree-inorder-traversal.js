/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * Runtime: 72 ms	Memorye: 39 MB
 * @param {TreeNode} root
 * @return {number[]}
 */
const inorderTraversal2 = function (root) {
    const res = [];

    const traverse = (node) => {
        if (node === null) {
            return;
        }

        traverse(node.left)

        res.push(node.val)

        traverse(node.right)
    }

    traverse(root);

    return res;
};

/*
    Runtime: 68 ms	Memory: 38 MB
*/
const inorderTraversal = function (root) {
    const res = [];

    let curr = root;
    let pre;

    while (curr !== null) {
        if (curr.left === null) {
            res.push(curr.val);
            curr = curr.right; // move to the next node
        } else { // has left subtree
            pre = curr.left;
            while (pre && pre.right !== null) { // find rightmost
                pre = pre.right
            }

            pre.right = curr; // put curr after the pre node
            tmp = curr; // store cur node
            curr = curr.left // move curr to the top of the new tree
            tmp.left = null; // original curr left to be null, avoid infinite loops
        }
    }

    return res;
};


/*
    Input: root = [1,null,2,3]
    Output: [1,3,2]
*/