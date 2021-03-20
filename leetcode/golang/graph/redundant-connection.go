package main

type UnionFind struct {
	rank   []int
	parent []int
}

func NewUnionFind(N int) *UnionFind {
	uf := &UnionFind{
		parent: make([]int, N),
	}

	for i := range uf.parent {
		uf.parent[i] = i
	}

	return uf
}

func (uf *UnionFind) Find(x int) int {
	if x == uf.parent[x] {
		return x
	}

	return uf.Find(uf.parent[x])
}

func (uf *UnionFind) Union(x, y int) {
	i := uf.Find(x)
	j := uf.Find(y)

	if i == j {
		return
	}

	uf.parent[i] = j
}

func findRedundantConnection(edges [][]int) []int {
	N := len(edges) + 1
	uf := NewUnionFind(N)

	for i := 0; i < N-1; i++ {
		x := uf.Find(edges[i][0])
		y := uf.Find(edges[i][1])

		if x == y {
			return edges[i]
		} else {
			uf.Union(x, y)
		}
	}

	return []int{}
}

func main() {
	edges := [][]int{{1, 2}, {1, 3}, {2, 3}}
	// output {2,3}
	// edges := [][]int{{1, 2}, {2, 3}, {3, 4}, {1, 4}, {1, 5}}
	// output {1,4}

	findRedundantConnection(edges)
}
