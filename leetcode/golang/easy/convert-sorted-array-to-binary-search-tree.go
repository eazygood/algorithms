package easy

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func sortedArrayToBST(nums []int) *TreeNode {
	start := 0
	end := len(nums) - 1

	return insertInBST(nums, start, end)
}

// Time: O(n)  Space: O(1)
func insertInBST(nums []int, start, end int) *TreeNode {
	if start > end {
		return nil
	}

	mid := (start + end) / 2
	tree := &TreeNode{nums[mid], nil, nil}

	tree.Left = insertInBST(nums, start, mid-1)
	tree.Right = insertInBST(nums, mid+1, end)

	return tree
}
