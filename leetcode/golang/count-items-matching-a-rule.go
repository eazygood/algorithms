package main

func countMatches(items [][]string, ruleKey string, ruleValue string) int {
	res := 0
	for _, item := range items {
		switch ruleKey {
		case "type":
			if item[0] == ruleValue {
				res++
			}
		case "color":
			if item[1] == ruleValue {
				res++
			}
		case "name":
			if item[2] == ruleValue {
				res++
			}
		}
	}

	return res
}

func main() {
	items := [][]string{{"phone", "blue", "pixel"}, {"computer", "silver", "phone"}, {"phone", "gold", "iphone"}}
	ruleKey := "type"
	ruleValue := "phone"

	countMatches(items, ruleKey, ruleValue)
}
