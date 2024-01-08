package heap

import (
	"container/heap"
	"sort"
)

type MinHeap []int

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func totalCost(costs []int, k int, candidates int) int64 {
	if candidates*2 >= len(costs) || k == len(costs) {
		return int64(calcLowestK(costs, k))
	}

	cost := 0
	mhFront, mhBack := &MinHeap{}, &MinHeap{}

	for i := 0; i < candidates; i++ {
		heap.Push(mhFront, costs[0])
		heap.Push(mhBack, costs[len(costs)-1])
		costs = costs[1 : len(costs)-1]
	}

	hired := 0
	for hired < k && len(costs) != 0 {
		f := heap.Pop(mhFront).(int)
		b := heap.Pop(mhBack).(int)

		if f <= b {
			cost += f
			heap.Push(mhFront, costs[0])
			costs = costs[1:]
			heap.Push(mhBack, b)
		} else {
			cost += b
			heap.Push(mhBack, costs[len(costs)-1])
			costs = costs[:len(costs)-1]
			heap.Push(mhFront, f)
		}

		hired++
	}

	if hired < k {
		cost += calcLowestK(append(*mhFront, *mhBack...), k-hired)
	}

	return int64(cost)
}

func calcLowestK(costs []int, k int) int {
	cost := 0
	sort.Ints(costs)

	for i := 0; i < k; i++ {
		cost += costs[i]
	}

	return cost
}
