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

var count int

func CountSingleRec(node *TreeNode) bool {
	if node == nil {
		return true
	}

	fmt.Println(node.Val)
	left := CountSingleRec(node.Left)
	right := CountSingleRec(node.Right)

	if !left || !right {
		fmt.Println("tut1 ")
		return false
	}

	if node.Left != nil && node.Val != node.Left.Val {
		fmt.Println("tut 2")
		return false
	}

	if node.Right != nil && node.Val != node.Right.Val {
		fmt.Println("tut 3")
		return false
	}

	fmt.Println("tut 4")

	count = count + 1

	return true

}

func main() {
	// tree := InitTree(5,1,5,5,5)
	// tree := TreeNode{Val: 5, Right: nil, Left: nil}
	// tree.Left = &TreeNode{Val: 4}
	// tree.Right =&TreeNode{Val: 5}
	// tree.Left.Left = &TreeNode{Val: 4}
	// tree.Left.Right = &TreeNode{Val: 4}
	// tree.Right.Right = &TreeNode{Val: 5}

	// CountSingleRec(&tree)
	// fmt.Println(count)

	tree2 := TreeNode{Val: 0, Right: nil, Left: nil}
	tree2.Left = &TreeNode{Val: 0}
	tree2.Right = &TreeNode{Val: 1}
	tree2.Left.Left = &TreeNode{Val: 0}
	tree2.Left.Right = &TreeNode{Val: 1}
	tree2.Left.Right.Right = &TreeNode{Val: 1}
	tree2.Left.Right.Left = &TreeNode{Val: 1}

	CountSingleRec(&tree2)
	fmt.Println(count)
}
