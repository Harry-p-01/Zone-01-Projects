package piscine

func Compact(ptr *[]string) int {
	var newLst []string
	for _, v := range *ptr {
		if v != "" {
			newLst = append(newLst, v)
		}
	}
	*ptr = newLst
	return len(newLst)
}
