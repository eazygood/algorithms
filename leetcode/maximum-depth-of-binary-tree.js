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
 * @return {number}
 */
 const maxDepth2 = function(root) {
    let depth = 0;
    
    const traverse = (node, dep) => {
        depth = Math.max(depth, dep);
        
        if (!node) {
            return depth
        }
        
        let depLeft = traverse(node.left, dep + 1)
        let depRight = traverse(node.right, dep + 1)        
        
        return Math.max(depLeft, depRight)
    }
    
    return traverse(root, 0);
};

// backtracking (DFS)
const maxDepth = function(root) {
    if (!root) {
        return 0;
    }
    
    let depth = 0;
    let node = root;
    
    const backtrack = (node, level) => {
        if (level > depth) {
            depth = level
        }
        
        node.left && backtrack(node.left, level + 1);
        node.right && backtrack(node.right, level + 1);
    }
    
    
    backtrack(node, 1);
    

    
    return depth;
};

const maxDepth3 = function(root) {
    let res = 0;
    const dfs = (node, depth) => {
        if (!node) {
            return depth;
        }

        depth += 1;

        res = Math.max(res, depth);

        dfs(node.left, depth);
        dfs(node.right, depth);

        return depth;
    }

    dfs(root, 0)

    return res;
};


/*
Input: root = [3,9,20,null,null,15,7]
Output: 3
*/

/*
Input: root = [1,null,2]
Output: 2
*/