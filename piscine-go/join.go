package piscine

func Join(strs []string, sep string) string {
	result := ""
	for index, char := range strs {
		result += char
		if index < len(strs)-1 {
			result += sep
		}
	}
	return result
}
