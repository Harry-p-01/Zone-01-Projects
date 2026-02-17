package piscine

func SplitWhiteSpaces(s string) []string {
	var return_str []string
	word := ""
	for a := 0; a < len(s); a++ {
		if string(s[a]) == " " {
			if len(word) > 0 {
				return_str = append(return_str, word)
				word = ""
			}
			continue
		}
		word += string(s[a])
	}
	for a := len(s) - 1; a >= 0; a-- {
		if string(s[a]) == " " {
			if len(word) > 0 {
				return_str = append(return_str, word)
				word = ""
			}
			break
		}
	}
	return return_str
}
