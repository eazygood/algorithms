package main

import (
	"strings"
)

func strWithout3a3b(a int, b int) string {
	res := []string{}

	for a > 0 || b > 0 {
		writeA := false
		N := len(res)

		if N >= 2 && res[N-1] == res[N-2] {
			writeA = res[N-1] == "b"
		} else {
			writeA = a >= b
		}

		if writeA {
			a--
			res = append(res, "a")
		} else {
			b--
			res = append(res, "b")
		}
	}

	return strings.Join(res, "")
}

func main() {
	a, b := 4, 2
	strWithout3a3b(a, b)
}
