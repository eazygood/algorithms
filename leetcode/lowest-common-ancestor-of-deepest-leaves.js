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
 * @return {TreeNode}
 */
 const lcaDeepestLeaves2 = function(root) {
    const findHighestDepth = (node) => {
        if (!node) {
            return -1;
        }
        
        return Math.max(findHighestDepth(node.left), findHighestDepth(node.right)) + 1
    }
    
    const deepest = findHighestDepth(root);
    const lca = (node, depth) => {
        if (!node) {
            return node;
        }
            
        if (depth == deepest) {
            return node;
        }
        
        const left = lca(node.left, depth + 1);
        const right = lca(node.right, depth + 1);
        
        
        return left && right ? node : left || right;
    } 
    
    
    return lca(root, 0);
};

// faster
const lcaDeepestLeaves = function(root) {
    let deepest = 0;
    let res = null;
    
    const dfs = (node, depth) => {
        deepest = Math.max(deepest, depth);
        
        if (!node) {
            return depth;
        }
        
        const deepestLeft = dfs(node.left, depth + 1);
        const deepestRight = dfs(node.right, depth + 1);
        
        if (deepestLeft === deepest && deepest === deepestRight) {
            res = node;
        }
        
        return Math.max(deepestLeft, deepestRight);
    }
    
    dfs(root, 0);
    
    return res;
};


/*
Input: root = [3,5,1,6,2,0,8,null,null,7,4]
Output: [2,7,4]
Explanation: We return the node with value 2, colored in yellow in the diagram.
The nodes coloured in blue are the deepest leaf-nodes of the tree.
Note that nodes 6, 0, and 8 are also leaf nodes, but the depth of them is 2, but the depth of nodes 7 and 4 is 3.

Input: root = [0,1,3,null,2]
Output: [2]
Explanation: The deepest leaf node in the tree is 2, the lca of one node is itself.
*/
