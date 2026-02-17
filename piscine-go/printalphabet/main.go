package main

import "github.com/01-edu/z01"

func main() {
	for p := 'a'; p <= 'z'; p++ {
		z01.PrintRune(p)
	}
	z01.PrintRune('\n')
}
