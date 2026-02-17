package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	itemcounts := make(map[string]int)
	start := 0
	for i, char := range str {
		if char == ' ' {
			itemcounts[str[start:i]]++
			start = i + 1
		}
	}
	itemcounts[str[start:]]++
	return itemcounts
}
