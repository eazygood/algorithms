package graph

// not me
func findCircleNum(isConnected [][]int) int {
	count := 0
	seen := make([]bool, len(isConnected))

	for i := 0; i < len(isConnected); i++ {
		if !seen[i] {
			count++
			dfs(i, seen, isConnected)
		}
	}

	return count
}

func dfs(curr int, seen []bool, isConnected [][]int) {
	seen[curr] = true
	for i := 0; i < len(isConnected); i++ {
		if isConnected[curr][i] == 0 {
			continue
		}

		if !seen[i] {
			dfs(i, seen, isConnected)
		}
	}
}

func findCircleNum2(isConnected [][]int) int {
	seen := make(map[int]bool)
	queue := make([]int, 0)
	nums := 0

	for i := 0; i < len(isConnected); i++ {
		if _, ok := seen[i]; !ok {
			seen[i] = true
			queue := append(queue, i)

			for len(queue) > 0 {
				curr := queue[0]
				seen[curr] = true

				queue = queue[1:]

				for j := 0; j < len(isConnected); j++ {
					if isConnected[curr][j] == 1 && seen[j] == false {
						queue = append(queue, j)
					}
				}
			}

			nums++
		}
	}

	// for len(queue) > 0 {
	//     curr := queue[0]
	//     cities := isConnected[curr]
	//     queue = queue[1:]

	//     for _, city := range cities {
	//         fmt.Printf("1 node: %v\n", city)
	//         if _, ok := seen[city]; !ok {
	//             queue = append(queue, city)
	//             seen[city] = true
	//         }
	//     }
	// }

	return nums
}
