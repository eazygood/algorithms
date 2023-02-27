package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

var DefaultValue int = -1024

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

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isNodePresent(root, node *TreeNode) bool {
	if root == nil {
		return false
	}

	if root.Val == node.Val {
		return true
	}

	return isNodePresent(root.Left, node) || isNodePresent(root.Right, node)
}

func findPath(root, target *TreeNode) []*TreeNode {
	var path []*TreeNode
	var dfs func(*TreeNode) bool

	dfs = func(n *TreeNode) bool {
		if n == nil {
			return false
		}

		path = append(path, n)

		if n == target {
			return true
		}

		if dfs(n.Left) {
			return true
		}

		if dfs(n.Right) {
			return true
		}

		path = path[:len(path)-1]

		return false
	}

	dfs(root)

	return path
}

func lowestCommonAncestor2(root, p, q *TreeNode) *TreeNode {
	pPath := findPath(root, p)
	qPath := findPath(root, q)

	var i int

	for i = 0; i < len(pPath) && i < len(qPath); i++ {
		if pPath[i] != qPath[i] {
			break
		}
	}

	return pPath[i-1]
}

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil || root == p || root == q {
		return root
	}

	left := lowestCommonAncestor(root.Left, p, q)
	right := lowestCommonAncestor(root.Right, p, q)

	if left != nil && right != nil {
		return root
	}

	if left != nil {
		return left
	}

	return right
}

func main() {
	tree := TreeNode{Val: 3, Right: nil, Left: nil}
	tree.Left = &TreeNode{Val: 5}
	tree.Right = &TreeNode{Val: 1}
	tree.Left.Left = &TreeNode{Val: 6}
	tree.Left.Right = &TreeNode{Val: 2}
	tree.Left.Right.Right = &TreeNode{Val: 4}
	tree.Left.Right.Left = &TreeNode{Val: 4}
	tree.Right.Right = &TreeNode{Val: 8}
	tree.Right.Left = &TreeNode{Val: 0}

	p := TreeNode{Val: 5, Right: nil, Left: nil}
	q := TreeNode{Val: 3, Right: nil, Left: nil}

	fmt.Println(lowestCommonAncestor(&tree, &p, &q))
}
