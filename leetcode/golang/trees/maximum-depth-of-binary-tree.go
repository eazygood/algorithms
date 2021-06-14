package main

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func maxDepth(root *TreeNode) int {
	return backtrack(root, 0)
}

func backtrack(node *TreeNode, level int) int {
	if node == nil {
		return level
	}

	level = level + 1

	left := backtrack(node.Left, level)
	right := backtrack(node.Right, level)

	if left > right {
		return left
	}

	return right
}

func main() {
	tr := InitTree(1, 0, 2)
	// tr := InitTree(3, 9, 20, 0, 0, 15, 7)
	maxDepth(tr)
}

// ----
var DefaultValue int = -1024

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func InsertNodeToTree(tree *TreeNode, node *TreeNode) {
	if tree == nil {
		return
	}

	if tree.Val == DefaultValue {
		tree.Val = node.Val
	}

	if node.Val > tree.Val {
		if tree.Right == nil {
			tree.Right = &TreeNode{Val: DefaultValue}
		}
		InsertNodeToTree(tree.Right, node)
	}

	if node.Val < tree.Val {
		if tree.Left == nil {
			tree.Left = &TreeNode{Val: DefaultValue}
		}
		InsertNodeToTree(tree.Left, node)
	}
}

func InitTree(values ...int) (root *TreeNode) {
	rootNode := TreeNode{Val: DefaultValue, Right: nil, Left: nil}
	for _, value := range values {
		node := TreeNode{Val: value}
		InsertNodeToTree(&rootNode, &node)
	}

	return &rootNode
}
