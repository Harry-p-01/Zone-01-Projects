package piscine

func ToUpper(s string) string {
	sliceRune := []rune(s)
	for index, char := range sliceRune {
		if char >= 'a' && char <= 'z' {
			sliceRune[index] = char - 32
		}
	}
	return string(sliceRune)
}
