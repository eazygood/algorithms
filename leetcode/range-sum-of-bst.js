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
 * @param {number} low
 * @param {number} high
 * @return {number}
 */
 var rangeSumBST = function(root, low, high) {
    const node = root;
    
    if (node === null) {
        return 0
    }
    
    // dfs
    let res = 0;
    
    const traverse= (node) => {
        if (node !== null) {
            if (low <= node.val && node.val <= high){
                res = res + node.val
            }     
        }
        
        if (node.left !== null) {
            traverse(node.left);
        }
        
        if (node.right !== null) {
            traverse(node.right);
        }
    }
    
    traverse(node);
    
    return res
    
    
    // bft approach
//     let res = 0;
//     let queue = [root]
    
//     while (queue.length > 0) {
//         let item = queue.shift();
//         let value = item.val;
        
//         if (low <= value && value <= high) {
//             res = res + value
//         }
        
//         if (item.left === null && item.right === null) {
//             continue;
//         }
        
//         if (item.left !== null) {
//             queue.push(item.left)
//         }
        
        
//         if (item.right !== null) {
//             queue.push(item.right)
//         }
//     }
    
    
//     return res;
};

var rangeSumBST2 = function(root, low, high) {
    const node = root;
    
    if (node === null) {
        return 0
    }
    
    // bft approach
    let res = 0;
    let queue = [root]
    
    while (queue.length > 0) {
        let item = queue.shift();
        let value = item.val;
        
        if (low <= value && value <= high) {
            res = res + value
        }
        
        if (item.left === null && item.right === null) {
            continue;
        }
        
        if (item.left !== null) {
            queue.push(item.left)
        }
        
        
        if (item.right !== null) {
            queue.push(item.right)
        }
    }
    
    
    return res;
};