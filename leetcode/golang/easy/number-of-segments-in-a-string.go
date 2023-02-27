package main

import (
	"regexp"
	"strings"
)

func countSegments(s string) int {
	if s == "" {
		return 0
	}

	s = strings.TrimSpace(s)
	r := regexp.MustCompile("\\s+")

	return len(strings.Split(r.ReplaceAllString(s, " "), " "))
}

func countSegments2(s string) int {
	if len(s) == 0 {
		return 0
	}

	return len(strings.Fields(s))
}
