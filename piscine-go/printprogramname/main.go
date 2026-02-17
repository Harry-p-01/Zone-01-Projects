package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	programName := os.Args[0]
	lastlash := 0
	for i, a := range programName {
		if a == '/' {
			lastlash = i + 1
		}
	}
	baseName := programName[lastlash:]
	for _, a := range baseName {
		z01.PrintRune(a)
	}
	z01.PrintRune('\n')
}
