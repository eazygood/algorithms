package medium

import "sort"

func closeStrings(word1 string, word2 string) bool {
	if len(word1) != len(word2) {
		return false
	}

	m1 := make(map[rune]int)
	m2 := make(map[rune]int)

	for _, w := range word1 {
		m1[w]++
	}

	for _, w := range word2 {
		m2[w]++
	}

	for key, _ := range m1 {
		if _, ok := m2[key]; !ok {
			return false
		}
	}

	k1 := make([]int, 0, len(m1))
	k2 := make([]int, 0, len(m2))

	for _, v := range m1 {
		k1 = append(k1, v)
	}

	for _, v := range m2 {
		k2 = append(k2, v)
	}

	sort.Ints(k1)
	sort.Ints(k2)

	for i, _ := range k1 {
		if k1[i] != k2[i] {
			return false
		}
	}

	return true
}
