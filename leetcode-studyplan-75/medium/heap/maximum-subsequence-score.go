package heap

import (
	"container/heap"
	"sort"
)

// An IntHeap is a min-heap of ints.
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func (h IntHeap) Top() any {
	return h[0]
}

// not me
func maxScore(nums1 []int, nums2 []int, k int) int64 {
	if len(nums1) != len(nums2) {
		return 0
	}

	a := make([][2]int, len(nums1))

	for i := 0; i < len(nums1); i++ {
		a[i] = [2]int{nums1[i], nums2[i]}
	}

	sort.Slice(a, func(i, j int) bool {
		return a[i][1] > a[j][1]
	})

	minHeap := &IntHeap{}

	var n1Sum, res int64

	for i := 0; i < len(a); i++ {
		n1 := int64(a[i][0])
		n1Sum += n1
		heap.Push(minHeap, a[i][0])

		if minHeap.Len() > k {
			n1Pop := int64(heap.Pop(minHeap).(int))
			n1Sum -= n1Pop
		}

		if minHeap.Len() == k {
			n2 := int64(a[i][1])
			res = max(res, n1Sum*n2)
		}
	}

	return res
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}

	return b
}

func findMin(values ...int) int {
	if len(values) < 1 {
		return 0
	}

	min := values[0]
	for _, v := range values {
		if v < min {
			min = v
		}
	}

	return min
}
