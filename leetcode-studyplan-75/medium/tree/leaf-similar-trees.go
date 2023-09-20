package tree

// almost me
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func leafSimilar(root1 *TreeNode, root2 *TreeNode) bool {
	n1 := make([]int, 0)
	n2 := make([]int, 0)
	traverse(root1, &n1)
	traverse(root2, &n2)

	if len(n1) != len(n2) {
		return false
	}

	for i, v := range n1 {
		if n2[i] != v {
			return false
		}
	}

	return true
}

func traverse(tree *TreeNode, leaf *[]int) {
	if tree == nil {
		return
	}

	if tree.Left == nil && tree.Right == nil {
		*leaf = append(*leaf, tree.Val)
	}

	traverse(tree.Left, leaf)
	traverse(tree.Right, leaf)
}
