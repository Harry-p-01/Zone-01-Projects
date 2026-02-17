package main

import (
	"fmt"
	"os"
)

func main() {
	for _, args := range os.Args[1:] {
		if args == "01" || args == "galaxy" || args == "galaxy 01" {
			fmt.Println("Alert!!!")
			return
		}
	}
}
