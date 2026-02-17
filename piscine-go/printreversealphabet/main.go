package main

import "github.com/01-edu/z01"

func main() {
	for p := 'z'; p >= 'a'; p-- {
		z01.PrintRune(p)
	}
	z01.PrintRune('\n')
}
