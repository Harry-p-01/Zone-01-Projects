package piscine

func NRune(s string, n int) rune {
	sliceRune := []rune(s)
	RuneCount := len(sliceRune)
	if n > 0 && n <= RuneCount {
		return sliceRune[n-1]
	} else {
		return 0
	}
}
