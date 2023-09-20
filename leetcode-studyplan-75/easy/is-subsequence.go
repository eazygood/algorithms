package easy

func isSubsequenceTaken(s, t string) bool {
	k := 0
	for i := 0; i < len(t); i++ {
		if k < len(s) && s[k] == t[i] {
			k++
		}
	}

	return len(s) == k
}

// sam aug 16, 2023
func isSubsequence(s string, t string) bool {
	if len(s) < 1 {
		return true
	}

	for i := 0; i < len(t); i++ {
		fast := t[i]
		slow := s[0]

		if fast == slow {
			s = s[1:]
		}

		if len(s) < 1 {
			return true
		}

	}

	return false
}

// mar 19, 2022
func isSubsequence2(s string, t string) bool {

	j := 0
	m := len(s)
	n := len(t)
	for i := 0; i < n && j < m; i++ {
		if s[j] == t[i] {
			j++
		}
	}

	return j == m
}
