package graph

// me
// dfs
func canVisitAllRooms(rooms [][]int) bool {
	visited := make(map[int]bool, len(rooms))

	v := dfs(rooms, 0, visited)

	return len(v) == len(rooms)
}

func dfs(rooms [][]int, vertex int, visited map[int]bool) map[int]bool {
	visited[vertex] = true
	for _, v := range rooms[vertex] {
		if !visited[v] {
			dfs(rooms, v, visited)
		}
	}

	return visited
}

// not me
// bfs
func canVisitAllRooms2(rooms [][]int) bool {
	visited := map[int]bool{0: true}
	queue := []int{0}

	for len(queue) > 0 {
		curr := queue[0]
		keys := rooms[curr]
		queue = queue[1:]

		for _, newKey := range keys {
			if _, ok := visited[newKey]; !ok {
				queue = append(queue, newKey)
				visited[newKey] = true
			}
		}
	}

	if len(visited) == len(rooms) {
		return true
	}

	return false

}
