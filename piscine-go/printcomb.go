package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for k := '0'; k <= '9'; k++ {
		for l := '0'; l <= '9'; l++ {
			for m := '0'; m <= '9'; m++ {
				if k >= l || k >= m || l >= m {
					continue
				}
				z01.PrintRune(k)
				z01.PrintRune(l)
				z01.PrintRune(m)
				if !(k == '7' && l == '8' && m == '9') {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
			}
		}
	}

	z01.PrintRune('\n')
}
