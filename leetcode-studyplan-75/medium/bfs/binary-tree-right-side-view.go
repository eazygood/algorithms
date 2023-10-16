package bfs

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
// not me
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func rightSideView(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	output := make([]int, 0)

	q := []*TreeNode{root}

	for len(q) > 0 {
		var rightMost *TreeNode
		size := len(q)

		for count := 0; count < size; count++ {
			node := q[0]
			rightMost = node
			q = q[1:]

			if node.Left != nil {
				q = append(q, node.Left)
			}

			if node.Right != nil {
				q = append(q, node.Right)
			}
		}

		output = append(output, rightMost.Val)
	}

	return output
}

func rightSideView2(root *TreeNode) []int {
	res := make([]int, 0)
	if root == nil {
		return res
	}
	q := []*TreeNode{root}

	for len(q) > 0 {
		n := len(q)
		for i := 0; i < n; i++ {
			node := q[0]

			q = q[1:]

			if i == n-1 {
				res = append(res, node.Val)
			}

			if node.Left != nil {
				q = append(q, node.Left)
			}

			if node.Right != nil {
				q = append(q, node.Right)
			}
		}
	}

	return res
}
