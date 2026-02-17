package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 || nb > 20 {
		return 0
	}
	b := 1
	for i := 1; i <= nb; i++ {
		b = b * i
	}
	return b
}
