package bst


type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func minDepthBFS(root *TreeNode) int {
    if root == nil {
        return 0
    }
    
    queue := []*TreeNode{root}
    
    depth := 1
    
    for len(queue) > 0 {
        s := len(queue)
        for i := 0; i < s; i++ {
            curr := queue[0]
            queue = queue[1:]
            
            if curr.Left == nil && curr.Right == nil {
                return depth
            }
            
            if curr.Left != nil {
                queue = append(queue, curr.Left)
            }
            
            if curr.Right != nil {
                queue = append(queue, curr.Right)
            }
        }
        
        depth++
    }
    
    return -1
}


func min(a, b int) int {
    if a < b {
        return a
    } else {
        return b
    }
}

/*
	Depth First Search - recrusively
*/
func minDepthDFS(root *TreeNode) int {
    if root == nil {
        return 0
    }
    
    if root.Left == nil {
        return minDepthDFS(root.Right) + 1
    }
    
    if root.Right == nil {
        return minDepthDFS(root.Left) + 1
    }
    
    return min(minDepthDFS(root.Left), minDepthDFS(root.Right)) + 1
}