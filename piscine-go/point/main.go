package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func printString(s string) {
	for _, char := range s {
		z01.PrintRune(char)
	}
}

func printNbr(n int) {
	nb := '0'
	for i := 0; i < n; i++ {
		nb++
	}
	z01.PrintRune(nb)
}

func main() {
	points := &point{}

	setPoint(points)
	printString("x = ")
	printNbr(points.x / 10)
	printNbr(points.x % 10)
	printString(", y = ")
	printNbr(points.y / 10)
	printNbr(points.y % 10)
	z01.PrintRune('\n')
}
