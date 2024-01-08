package greedy

import "container/heap"

type MaxHeap []int

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MaxHeap) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(int))
}

func (h MaxHeap) Empty() bool {
	return len(h) == 0
}

func (h MaxHeap) Top() any {
	return h[0]
}

func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func minRefuelStops(target int, startFuel int, stations [][]int) int {
	if startFuel >= target {
		return 0
	}

	maxHeap := &MaxHeap{}
	heap.Init(maxHeap)
	i := 0
	n := len(stations)
	stops := 0
	maxDistance := startFuel

	for maxDistance < target {
		if i < n && stations[i][0] <= maxDistance {
			heap.Push(maxHeap, stations[i][1])
			i++
		} else if maxHeap.Empty() {
			return -1
		} else {
			maxDistance += heap.Pop(maxHeap).(int)
			stops++
		}
	}

	return stops
}
