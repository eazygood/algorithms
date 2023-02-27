package main

import "fmt"

type Node struct {
	Key   int
	Left  *Node
	Right *Node
}

func (n *Node) Insert(k int) {
	if n.Key < k {
		n.Right = &Node{Key: k}
	} else if n.Key > k {
		n.Left = &Node{Key: k}
	}
}

func (n *Node) Search(k int) bool {
	if n == nil {
		return false
	}

	if n.Key < k {
		return n.Right.Search(k)
	} else if n.Key > k {
		return n.Left.Search(k)
	}

	return true
}

func main() {
	tree := &Node{Key: 100}

	tree.Insert(101)
	tree.Insert(52)
	tree.Insert(200)
	tree.Insert(2)
	fmt.Println(tree)

	fmt.Println(tree.Search(200))
}
