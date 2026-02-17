package piscine

func MakeRange(min, max int) []int {
	if max <= min {
		return nil
	}

	var fin []int = make([]int, max-min)
	for i, j := min, 0; i < max; i++ {
		fin[j] = i
		j++
	}

	return fin
}
