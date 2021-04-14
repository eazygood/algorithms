package main

import (
	"strings"
)

func maxDepthAfterSplit(seq string) []int {
	depths := []int{}

	a := 0
	b := 0
	splitter := strings.Split(seq, "")
	isOpen := "("

	for _, par := range splitter {
		if isOpen == par {
			if a <= b {
				a++
				depths = append(depths, 0)
			} else {
				b++
				depths = append(depths, 1)
			}
		} else {
			if a > b {
				a--
				depths = append(depths, 0)
			} else {
				b--
				depths = append(depths, 1)
			}
		}
	}

	return depths
}

func main() {
	// [0,1,1,1,1,0]
	seq := "(()())"

	maxDepthAfterSplit(seq)
}
