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
 * @param {number} k
 * @return {boolean}
 */

// BFS
const findTarget2 = function(root, k) {
    const set = new Set();
    const queue = [root];
    
    while (queue.length) {
        const cur = queue.shift();
        if (set.has(k - cur.val)) {
            return true;
        }
        
        set.add(cur.val);
        
        if (cur.left) {
            queue.push(cur.left);
        }
        
        if (cur.right) {
            queue.push(cur.right);
        }
    }
    
    return false;
};

// DFS
const findTarget = function(root, k) {
    const set = new Set();

    const dfs = (node) => {
        if (!node) {
            return;
        }
        
        if (set.has(k - node.val)) {
            return true;
        }
        
        set.add(node.val);
        
        return dfs(node.right) || dfs(node.left);
    }
    
    return dfs(root) || false;
};


/*
Input
	[2,1,3]
	3
*/