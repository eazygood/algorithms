package main

import "fmt"

type MaxHeap struct {
	slices []int
}

func (h *MaxHeap) Extract() int {
	extracted := h.slices[0]

	n := len(h.slices) - 1

	if len(h.slices) == 0 {
		fmt.Println("cannot extract because slices length is 0")

		return -1
	}
	h.slices[0] = h.slices[n]
	h.slices = h.slices[:n]

	h.maxHeapifyDown(0)

	return extracted
}

func (h *MaxHeap) Insert(key int) {
	h.slices = append(h.slices, key)
	h.maxHeapifyUp(len(h.slices) - 1)
}

// extract returns the largest key and removes it from the heap
func (h *MaxHeap) maxHeapifyUp(index int) {
	for h.slices[parent(index)] < h.slices[index] {
		h.swap(parent(index), index)
		index = parent(index)
	}
}

func (h *MaxHeap) maxHeapifyDown(index int) {
	lastIndex := len(h.slices) - 1
	l, r := left(index), right(index)
	childToCompare := 0
	// loop while index has at least one child
	for l <= lastIndex {
		// when left child is the only child
		if l == lastIndex {
			childToCompare = l
		} else if h.slices[l] > h.slices[r] { // when left child is larger
			childToCompare = l
		} else {
			childToCompare = r // when right child is larger
		}

		if h.slices[index] < h.slices[childToCompare] {
			h.swap(index, childToCompare)
			index = childToCompare
			l, r = left(index), right(index)
		} else {
			return
		}

	}
}

func parent(i int) int {
	return (i - 1) / 2
}

func left(i int) int {
	return 2*i + 1
}

func right(i int) int {
	return 2*i + 2
}

func (h *MaxHeap) swap(i1, i2 int) {
	h.slices[i1], h.slices[i2] = h.slices[i2], h.slices[i1]
}

func main() {
	m := MaxHeap{}
	fmt.Println(m)

	buildHeap := []int{10, 20, 30}

	for _, v := range buildHeap {
		m.Insert(v)
		fmt.Println(m)
	}
}
