package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
	} else if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
	} else {
		Filecontent, error := os.ReadFile(os.Args[1])
		if error != nil {
			fmt.Println("Wrong Filename")
		}
		fmt.Printf("%s", Filecontent)
	}
}
