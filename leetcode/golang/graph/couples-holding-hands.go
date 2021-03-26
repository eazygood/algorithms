package main

type UnionFind struct {
	rank   []int
	parent []int
	cycles int
}

func NewUnionFind(N int) *UnionFind {
	uf := &UnionFind{
		parent: make([]int, N),
		cycles: 0,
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
	uf.cycles++
}

func minSwapsCouples(row []int) int {
	N := len(row) / 2
	uf := NewUnionFind(N)

	for i := 0; i < len(row); i += 2 {
		uf.Union(row[i]/2, row[i+1]/2)
	}

	return uf.cycles
}

func main() {
	row := []int{0, 2, 1, 3, 4, 6, 5, 7}

	minSwapsCouples(row)
}
