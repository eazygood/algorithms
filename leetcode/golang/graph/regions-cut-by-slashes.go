package main

type UnionFind struct {
	count  int
	parent []int
	rank   []int
}

func New(n int) *UnionFind {
	uf := &UnionFind{
		parent: make([]int, n),
		rank:   make([]int, n),
		count:  n,
	}

	for i := range uf.parent {
		uf.parent[i] = i
	}

	return uf
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] == x {
		return x
	}

	uf.parent[x] = uf.Find(uf.parent[x])

	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) {
	i := uf.Find(x)
	j := uf.Find(y)
	if i == j {
		return
	}

	uf.parent[j] = i
	uf.count--
}

func regionsBySlashes(grid []string) int {
	N := len(grid)

	uf := New(N * N * 4)

	// cut every square to 4 parts, and mark them
	//      \top/
	//       \0/
	// left 3 X 1 right
	//       /2\
	//     /down\

	for i := 0; i < N; i++ {
		for j := 0; j < N; j++ {
			root := 4 * (i*N + j)
			char := grid[i][j]

			top := root + 0
			right := root + 1
			down := root + 2
			left := root + 3

			switch char {
			case '\\':
				uf.Union(top, right)
				uf.Union(down, left)
			case '/':
				uf.Union(top, left)
				uf.Union(down, right)
			default:
				uf.Union(top, right)
				uf.Union(right, down)
				uf.Union(down, left)
			}

			// down part union down square's top
			if i+1 < N {
				uf.Union(down, root+4*N+0)
			}

			// right part union right square's left
			if j+1 < N {
				uf.Union(right, root+4+3)
			}
		}
	}

	return uf.count
}

func main() {
	grid := []string{" /", "/ "}
	// output: 2
	regionsBySlashes(grid)
}
