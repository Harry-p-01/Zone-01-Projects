package piscine

func ReverseMenuIndex(menu []string) []string {
	x := len(menu)
	reversed := make([]string, x)

	for i := 0; i < x; i++ {
		reversed[x-1-i] = menu[i]
	}
	return reversed
}
