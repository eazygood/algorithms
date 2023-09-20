package easy

func reverseVowels(s string) string {
	r := []byte(s)
	i := 0
	j := len(r) - 1

	for i < j {
		a := r[i]
		b := r[j]

		if isVowel(a) && isVowel(b) {
			r[i], r[j] = r[j], r[i]
			i++
			j--

			continue
		}

		if !isVowel(a) {
			i++
		}

		if !isVowel(b) {
			j--
		}
	}

	return string(r)
}

func isVowel(r byte) bool {
	if r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' {
		return true
	}

	if r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U' {
		return true
	}

	return false
}
