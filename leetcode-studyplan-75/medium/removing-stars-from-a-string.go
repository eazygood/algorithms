package medium

import "strings"

// myself
func removeStars(s string) string {
	var stack []byte

	for i := 0; i < len(s); i++ {
		if s[i] != '*' {
			stack = append(stack, s[i])
			continue
		}

		if len(stack) > 0 {
			stack = stack[:len(stack)-1]
		}
	}

	return string(stack)
}

func removeStars2(s string) string {
	var str string

	for _, ch := range s {
		char := string(ch)
		// fmt.Println(ch, char)
		if char != "*" {
			str += char
			continue
		}

		if len(str) > 0 {
			// stack = stack[:len(stack)-1]
			str = str[:len(str)-1]
		}
	}

	return str
}

func removeStars1(s string) string {
	stack := []string{}

	for _, char := range s {
		ch := string(char)
		if ch != "*" {
			stack = append(stack, ch)
			continue
		}

		if len(stack) > 0 {
			stack = stack[:len(stack)-1]
		}
	}

	return strings.Join(stack, "")
}
