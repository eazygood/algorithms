package main

func dfs(rooms [][]int, visited []bool, nextRoom int, roomVisited int, N int) int {
	if !visited[nextRoom] {
		keys := rooms[nextRoom]
		visited[nextRoom] = true
		roomVisited++

		for i := 0; i < len(keys); i++ {
			if roomVisited == N {
				break
			}

			nextRoom := keys[i]
			roomVisited = dfs(rooms, visited, nextRoom, roomVisited, N)
		}

		return roomVisited
	}

	return roomVisited
}

func canVisitAllRooms(rooms [][]int) bool {
	visited := make([]bool, len(rooms))
	N := len(rooms)
	roomVisited := dfs(rooms, visited, 0, 0, N)

	return roomVisited == N
}

func main() {
	rooms := [][]int{{1, 3}, {3, 0, 1}, {2}, {0}}
	//output false
	canVisitAllRooms(rooms)
}
