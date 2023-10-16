package backtrack

// not me
// solve with backtracking
func letterCombinations(digits string) []string {
	m := map[string]string{
		"2": "abc",
		"3": "def",
		"4": "ghi",
		"5": "jkl",
		"6": "mno",
		"7": "pqrs",
		"8": "tuv",
		"9": "wxyz",
	}

	res := []string{}

	if len(digits) == 0 {
		return res
	}

	var backtrack func(i int, curr string, digitsMap map[string]string, digits string)
	backtrack = func(i int, curr string, digitsMap map[string]string, digits string) {
		if len(curr) == len(digits) {
			res = append(res, curr)
			return
		}

		for _, c := range digitsMap[string(digits[i])] {
			backtrack(i+1, curr+string(c), digitsMap, digits)
		}
	}

	backtrack(0, "", m, digits)

	return res
}

// bfs
func letterCombinations2(digits string) []string {
	res := []string{}

	if len(digits) == 0 {
		return res
	}

	m := make(map[byte][]string, 0)

	m['2'] = []string{"a", "b", "c"}
	m['3'] = []string{"d", "e", "f"}
	m['4'] = []string{"g", "h", "i"}
	m['5'] = []string{"j", "k", "l"}
	m['6'] = []string{"m", "n", "o"}
	m['7'] = []string{"p", "q", "r", "s"}
	m['8'] = []string{"t", "u", "v"}
	m['9'] = []string{"w", "x", "y", "z"}

	if len(digits) == 1 {
		return m[digits[0]]
	}

	res = m[digits[0]]

	for i := 1; i < len(digits); i++ {
		k := len(res)

		for j := 0; j < k; j++ {
			s := res[0]
			res = res[1:]

			for l := 0; l < len(m[digits[i]]); l++ {
				res = append(res, s+m[digits[i]][l])
			}
		}
	}

	return res
}
