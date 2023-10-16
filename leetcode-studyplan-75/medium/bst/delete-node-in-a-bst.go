/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func deleteNode(root *TreeNode, key int) *TreeNode {
	if root == nil {
		return root
	}

	if root.Val == key {
		if root.Left == nil && root.Right == nil {
			return nil
		}

		if root.Left == nil && root.Right != nil {
			return root.Right
		}

		if root.Left != nil && root.Right == nil {
			return root.Left
		}

		if root.Left != nil && root.Right != nil {
			minSubTreeNode := getMin(root.Right)
			leftSubTree := root.Left
			rightSubTree := deleteNode(root.Right, minSubTreeNode.Val)
			minSubTreeNode.Left = leftSubTree
			minSubTreeNode.Right = rightSubTree

			return minSubTreeNode
		}
	}

	if root.Val > key {
		root.Left = deleteNode(root.Left, key)
	} else if root.Val < key {
		root.Right = deleteNode(root.Right, key)
	}

	return root
}

func getMin(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	if root.Left == nil {
		return root
	}

	return getMin(root.Left)
}
