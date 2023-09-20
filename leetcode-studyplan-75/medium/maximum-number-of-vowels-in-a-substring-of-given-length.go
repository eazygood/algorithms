package medium

// not me
func maxVowels(s string, k int) int {
	count := 0

	for i := 0; i < k; i++ {
		if isVowel(rune(s[i])) {
			count++
		}
	}

	maxVowels := 0

	if maxVowels < count {
		maxVowels = count
	}

	for i := k; i < len(s); i++ {
		if isVowel(rune(s[i])) {
			count++
		}

		if isVowel(rune(s[i-k])) {
			count--
		}

		maxVowels = max(maxVowels, count)

	}

	return maxVowels
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func isVowel(ch rune) bool {
	if ch == 'a' || ch == 'e' || ch == 'i' || ch == 'o' || ch == 'u' {
		return true
	}

	return false
}
