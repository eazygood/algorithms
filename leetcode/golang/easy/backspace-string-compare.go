package easy

import "strings"

// stack

func backspaceCompare(s string, t string) bool {
    s1 := findBackspace(s)
    s2 := findBackspace(t)
    
    return s1 == s2
}

func findBackspace(s string) string {
    stack := make([]string, 0)
    counter := 0
    
    for _, char := range s {
        if char == '#' {
            if len(stack) > 0 {
                pop(&stack)
            } else {
                counter++
            }
        } else {
            stack = append(stack, string(char))
        }
    }
    
    
    return strings.Join(stack, "")
}

func pop(l *[]string) {
    length := len(*l)
    *l = (*l)[:length - 1]

    return
}