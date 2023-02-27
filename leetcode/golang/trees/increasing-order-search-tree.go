package trees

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

 var prev *TreeNode

 func increasingBST(root *TreeNode) *TreeNode {
	 dummy := &TreeNode{}
	 prev = dummy
	 
	 inOrder(root)
	 
	 return dummy.Right
 }
 
 
 func inOrder(root *TreeNode) {
	 if root == nil {
		 return
	 }
	 
	 inOrder(root.Left)
	 
	 prev.Right = root
	 prev = root
	 prev.Left = nil
	 
	 
	 inOrder(root.Right)
	 
	 return
 }