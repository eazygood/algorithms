package medium

// not me
// Greedy approach
// O(n)
func predictPartyVictory2(senate string) string {
	var radiant, dire []int

	for i, ch := range senate {
		if ch == 'R' {
			radiant = append(radiant, i)
		} else {
			dire = append(dire, i)
		}
	}

	n := len(senate)

	for len(radiant) > 0 && len(dire) > 0 {
		if radiant[0] < dire[0] {
			radiant = append(radiant, radiant[0]+n) // popleft and add offset for adding at the end of the queue
		} else {
			dire = append(dire, radiant[0]+n) // popleft and add offset for adding at the end of the queue
		}

		radiant = radiant[1:]
		dire = dire[1:]
	}

	if len(radiant) > 0 {
		return "Radiant"
	}

	return "Dire"
}
