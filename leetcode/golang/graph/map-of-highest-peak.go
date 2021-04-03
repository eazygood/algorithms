package main

type FIFO struct {
	queue []interface{}
}

func New() *FIFO {
	return &FIFO{
		queue: make([]interface{}, 0),
	}
}

// Push
func (f *FIFO) Push(node interface{}) {
	f.queue = append(f.queue, node)
}

// Poll
func (f *FIFO) Poll() interface{} {
	if len(f.queue) == 0 {
		return nil
	}

	node := f.queue[0]
	f.queue[0] = nil
	f.queue = f.queue[1:]

	return node
}

func highestPeak(isWater [][]int) [][]int {
	direction := []int{0, 1, 0, -1, 0}
	m := len(isWater)
	n := len(isWater[0])
	height := make([][]int, m)

	// fill height with []int{}
	for k := 0; k < m; k++ {
		height[k] = make([]int, n)
	}

	// create queue (linkedList)
	queue := New()

	// check water and land with 0 or -1 and push land coordinates to queue
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if isWater[i][j] == 1 {
				height[i][j] = 0
				queue.Push([]int{i, j})
			} else {
				height[i][j] = -1
			}
		}
	}

	for {
		// get first element of queue
		cell := queue.Poll()
		if cell == nil {
			break
		}

		var row int
		var col int

		// get value from interface (its tricky to take value from interface)
		switch t := cell.(type) {
		case []int:
			row = t[0]
			col = t[1]
		}

		for p := 0; p < 4; p++ {
			x := row + direction[p]
			y := col + direction[p+1]
			if x >= 0 && x < m && y >= 0 && y < n && height[x][y] < 0 {
				height[x][y] = height[row][col] + 1
				queue.Push([]int{x, y})
			}
		}
	}

	return height
}

func main() {
	isWater := [][]int{{0, 1}, {0, 0}}
	// isWater := [][]int{{0, 0, 1}, {1, 0, 0}, {0, 0, 0}}

	highestPeak(isWater)
}
