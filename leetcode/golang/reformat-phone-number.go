package main

import (
	"fmt"
	"strings"
)

func reformatNumber(number string) string {
	clearNumbers := strings.Replace(strings.Replace(number, "-", "", -1), " ", "", -1)

	if len(clearNumbers) == 2 || len(clearNumbers) == 3 {
		return clearNumbers
	}

	runes := []rune(clearNumbers)
	n := []string{}
	for _, char := range runes {

		switch {
		case char >= '0' && char <= '9':
			n = append(n, string(char))
		}
	}

	fmt.Print(n)

	return ""
}

func main() {
	reformatNumber("--17-5 229 35-39475 ")
}
