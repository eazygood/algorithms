package main

import "fmt"

func dfs(node []int, graph [][]int, target int, aggr *[][]int) {
	last := node[len(node)-1]

	if last == target {
		*aggr = append(*aggr, node)
		return
	}

	for _, next := range graph[last] {
		newNode := make([]int, len(node)+1)
		copy(newNode, node)
		newNode[len(newNode)-1] = next
		dfs(newNode, graph, target, aggr)
	}
}

func allPathsSourceTarget(graph [][]int) [][]int {
	aggr := [][]int{}

	dfs([]int{0}, graph, len(graph)-1, &aggr)

	fmt.Print(aggr)
	return [][]int{{}}
}

func main() {
	// graph := [][]int{{1, 2}, {3}, {3}, {}}
	// Output: [[0,1,3],[0,2,3]]
	graph := [][]int{{4, 3, 1}, {3, 2, 4}, {3}, {4}, {}}
	//Output: [[0,4],[0,3,4],[0,1,3,4],[0,1,2,3,4],[0,1,4]]
	// graph := [][]int{{1},{}}
	//Output: [[0,1]]

	allPathsSourceTarget(graph)
}
