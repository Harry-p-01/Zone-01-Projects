package piscine

func AlphaCount(s string) int {
	var count int = 0
	for _, character := range s {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' {
			count++
		}
	}
	return count
}
