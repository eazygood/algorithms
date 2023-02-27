package main

func main() {
	input := [][]int{{1, 1, 1}, {1, 1, 0}, {1, 0, 1}}

	floodFill(input, 1, 1, 2)
}
func floodFill(image [][]int, sr int, sc int, color int) [][]int {

	if color == image[sr][sc] {
		return image
	}

	rows := len(image)
	cols := len(image[0])
	source := image[sr][sc]

	output := dfs(image, sr, sc, color, rows, cols, source)

	return output
}

func dfs(image [][]int, sr, sc, color int, rows, cols int, source int) [][]int {
	if sr < 0 || sr >= rows || sc < 0 || sc >= cols {
		return image
	} else if image[sr][sc] != source {
		return image
	}

	image[sr][sc] = color

	dfs(image, sr-1, sc, color, rows, cols, source) // TOP
	dfs(image, sr+1, sc, color, rows, cols, source) // DOWN
	dfs(image, sr, sc-1, color, rows, cols, source) // LEFT
	dfs(image, sr, sc+1, color, rows, cols, source) // RIGHT

	return image
}
