package piscine

func TrimAtoi(s string) int {
	sign := 1
	number := 0
	foundNumber := false

	for _, char := range s {
		if char == '-' && !foundNumber {
			sign = -1
		} else if char >= '0' && char <= '9' {
			number = number*10 + int(char-'0')
			foundNumber = true
		}
	}
	return number * sign
}
