package tree

// not me
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
 func goodNodes(root *TreeNode) int {
    return traverse(root, root.Val)
}

func traverse(node *TreeNode, maxVal int) int {
    if node == nil {
        return 0
    }

    
    count := 0
    if node.Val >= maxVal {
        count = 1
    }

    maxVal = max(maxVal, node.Val)

    count += traverse(node.Left, maxVal)
    count += traverse(node.Right, maxVal)

    return count
}

func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}