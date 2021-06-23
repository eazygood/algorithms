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
 const invertTree2 = function(root) {
    const swap = (node) => {
        if (!node) {
            return node;
        }
        
        let tmp = node.left;
        node.left = node.right;
        
        node.right = tmp;
        
        swap(node.left)
        swap(node.right);
    }
    
    swap(root);
    
    return root
};


const invertTree = function(root) {
    if (!root) {
        return root
    }
    
    const queue = new Set();
    
    queue.add(root);
    
    const swap = (node) => {
        let tmp = node.left;
        node.left = node.right;
        
        node.right = tmp;
        
        return node;
    }
    
    
    for (let curr of queue) {
        swap(curr);
        
        if (curr.left) {
            queue.add(curr.left)
        }
        
        
        if (curr.right) {
            queue.add(curr.right);
        }
    }
    
    
    return root
};

/*
Input: root = [4,2,7,1,3,6,9]
Output: [4,7,2,9,6,3,1]

Input: root = [2,1,3]
Output: [2,3,1]

Input: root = []
Output: []

*/
