package main

func generate(numRows int) [][]int {
	rows := make([][]int, 0, numRows)

	for i := 0; i < numRows; i++ {
		row := make([]int, 0, i+1)
		for j := 0; j <= i; j++ {
			switch {
			case j == 0 || j == i:
				row = append(row, 1)
			default:
				row = append(row, rows[i-1][j-1]+rows[i-1][j])
			}
		}

		rows = append(rows, row)
	}

	return rows
}

func main() {
	numRows := 5
	generate(numRows)
}
