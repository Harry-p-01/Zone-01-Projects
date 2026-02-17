package piscine

func JumpOver(str string) string {
	if len(str) < 3 {
		return "\n"
	}
	var returnstr string
	for i := range str {
		if (i+1)%3 == 0 {
			returnstr = returnstr + string(str[i])
		}
	}
	return returnstr + "\n"
}
