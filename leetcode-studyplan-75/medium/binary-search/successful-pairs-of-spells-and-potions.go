package binarysearch

import "sort"

// almost me
func successfulPairs(spells []int, potions []int, success int64) []int {
	sort.Ints(potions)

	res := make([]int, 0)

	for _, spell := range spells {
		// i := sort.Search(len(potions), func (i int) bool {
		//     return int(success) >= i*spell
		// })

		count := findSuccessSpell(spell, potions, int(success))
		// count := bruteForce(spell, potions, int(success));

		res = append(res, count)
	}

	return res
}

func bruteForce(spell int, potions []int, success int) int {
	count := 0
	for _, p := range potions {
		if spell*p < success {
			continue
		}

		count += 1
	}

	return count
}

func findSuccessSpell(spell int, potions []int, s int) int {
	low := 0
	high := len(potions) - 1

	for low <= high {
		mid := low + (high-low)/2

		v := potions[mid] * spell

		if v < s {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return len(potions) - low
}
