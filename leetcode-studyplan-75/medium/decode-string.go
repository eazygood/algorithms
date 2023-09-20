package medium

import (
	"strconv"
	"strings"
	"unicode"
)

// not me
type stackItem struct {
	str   string
	count int
}

func decodeString(s string) string {
	count := 0
	countStr := ""
	currStr := ""

	var stack []stackItem

	for _, ch := range s {
		if unicode.IsDigit(ch) {
			countStr += string(ch)
		} else if ch == '[' {
			count, _ = strconv.Atoi(countStr)
			countStr = ""
			stack = append(stack, stackItem{
				str:   currStr,
				count: count,
			})

			currStr = ""
			count = 0
		} else if ch == ']' {
			last := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			currStr = last.str + strings.Repeat(currStr, last.count)
		} else {
			currStr += string(ch)
		}
	}

	return currStr
}
