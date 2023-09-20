package medium

import "strings"

func reverseWords(s string) string {
	a := strings.Split(standartizeSpace(s), " ")
	last := len(a) - 1

	for i := 0; i < len(a)/2; i++ {
		a[i], a[last-i] = a[last-i], a[i]
	}

	return strings.Join(a, " ")
}

func standartizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
