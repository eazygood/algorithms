package main

func isIsomorphic(s string, t string) bool {

	hash1 := make(map[byte]byte)
	hash2 := make(map[byte]struct{})

	for idx := range s {
		if v, ok := hash1[s[idx]]; ok {
			if v != t[idx] {
				return false
			}

			continue
		}

		if _, ok := hash2[t[idx]]; ok {
			return false
		}

		hash1[s[idx]] = t[idx]
		hash2[t[idx]] = struct{}{}
	}

	return true

	// hash1 := make(map[byte]int)
	// hash2 := make(map[byte]int)

	// for pos, char := range s {
	// 	if hash1[s[char]] != hash2[t[char]] {
	// 		return false
	// 	}

	// 	hash1[s[char]] = pos
	// 	hash2[t[char]] = pos
	// }

	// return true
}

func main() {
	s := "egg"
	t := "add"

	isIsomorphic(s, t)

}

/*
Input: s = "egg", t = "add"
Output: true
*/
