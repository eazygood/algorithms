package main

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

var sum int = 0

func deepestLeavesSum(root *TreeNode) int {
	traverse(root, 0)

	// fmt.Println(val)

	return sum
}

func traverse(root *TreeNode, depth int) (value int, deepest int) {
	if root == nil {
		return 0, 0
	}

	if root.Left == nil && root.Right == nil {
		return root.Val, depth
	}

	lVal, lDep := traverse(root.Left, depth+1)
	rVal, rDep := traverse(root.Right, depth+1)

	if lDep > rDep {
		value = lVal
		deepest = lDep
	}

	if lDep == rDep {
		value = lVal + rVal
		deepest = lDep
	}

	if lDep < rDep {
		value = rVal
		deepest = rDep
	}

	return
}
func bfsTraverse(root *TreeNode) int {
	deepest := 0

	h := []*TreeNode{root}

	for len(h) > 0 {
		sum := 0
		n := len(h)

		for i := 0; i < n; i++ {
			node := h[0]
			h = h[1:]
			sum += node.Val

			if node.Left != nil {
				h = append(h, node.Left)
			}

			if node.Right != nil {
				h = append(h, node.Right)
			}
		}
		deepest = sum

	}

	return deepest
}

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

func main() {

	tr := InitTree(1, 2, 3, 4, 5, 0, 6, 7, 0, 0, 0, 0, 8)

	// fastest
	deepestLeavesSum(tr)

	// slower
	bfsTraverse(tr)
}
