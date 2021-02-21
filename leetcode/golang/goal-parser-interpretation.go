package main

import (
	"strings"
)

func interpret(command string) string {
	result := strings.Replace(command, "(al)", "al", -1)
	result = strings.Replace(result, "()", "o", -1)

	return result
}

func main() {
	interpret("G()(al)")
}
