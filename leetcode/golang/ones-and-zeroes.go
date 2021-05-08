package main

func rejectOrAccept(strs []string, m, n, current int, largeSubset []string) {

}

func findMaxForm(strs []string, m int, n int) int {
	res := 0

	largeSubset := []string{}
	for i, _ := range strs {
		rejectOrAccept(strs, m, n, i, largeSubset)
	}

	return res
}

func main() {
	strs, m, n := []string{"10", "0001", "111001", "1", "0"}, 5, 3

	findMaxForm(strs, m, n)
}
