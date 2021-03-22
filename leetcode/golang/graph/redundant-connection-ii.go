package main

import (
	"fmt"
)

type UnionFind struct {
	rank []int
	root []int
}

func NewUnionFind(N int) *UnionFind {
	uf := &UnionFind{
		root: make([]int, N),
		rank: make([]int, N),
	}

	for i := range uf.root {
		uf.root[i] = i
	}

	return uf
}

func (uf *UnionFind) Find(x int) int {
	if x == uf.root[x] {
		return x
	}

	return uf.Find(uf.root[x])
}

func (uf *UnionFind) Union(x, y int) {
	parentX := uf.Find(x)
	parentY := uf.Find(y)

	if uf.rank[parentX] < uf.rank[parentY] {
		uf.root[parentX] = parentY
	} else if uf.rank[parentY] < uf.rank[parentX] {
		uf.root[parentY] = parentX
	} else {
		uf.root[parentX] = parentY
		uf.rank[parentY]++
	}
}

func findRedundantDirectedConnection(edges [][]int) []int {
	N := len(edges)
	uf := NewUnionFind(N + 1)
	parent := make([]int, N+1)
	conflict := 0
	cycle := 0

	for i := 0; i < N; i++ {
		if parent[edges[i][1]] != 0 {
			conflict = i
		} else {
			parent[edges[i][1]] = edges[i][0]
			sourceRoot := uf.Find(edges[i][0])
			targetRoot := uf.Find(edges[i][1])

			if sourceRoot == targetRoot {
				cycle = i
			} else {
				uf.Union(sourceRoot, targetRoot)
			}
		}
	}

	if cycle == 0 {
		fmt.Println("cycle")
		fmt.Println(edges[conflict])
		return edges[conflict]
	}

	if conflict == 0 {
		fmt.Println("conflict")
		fmt.Println(edges[cycle])
		return edges[cycle]
	}

	fmt.Println("usual")
	fmt.Println([]int{parent[edges[conflict][1]], edges[conflict][1]})

	return []int{parent[edges[conflict][1]], edges[conflict][1]}
}

func main() {
	// edges := [][]int{{2, 1}, {3, 1}, {4, 2}, {1, 4}}
	// [2,1]

	edges := [][]int{{1, 2}, {1, 3}, {2, 3}}
	// output {2,3}
	findRedundantDirectedConnection(edges)
}
