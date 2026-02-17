package piscine

func ToLower(s string) string {
	srune := []rune(s)
	for index, char := range srune {
		if char >= 'A' && char <= 'Z' {
			srune[index] = char + 32
		}
	}
	return string(srune)
}
