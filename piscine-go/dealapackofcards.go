package piscine

import (
	"fmt"
)

func DealAPackOfCards(deck []int) {
	for i := range deck {
		if i == 0 {
			fmt.Printf("Player 1: %v, %v, %v\n", deck[0], deck[1], deck[2])
		} else if i == 3 {
			fmt.Printf("Player 2: %v, %v, %v\n", deck[3], deck[4], deck[5])
		} else if i == 6 {
			fmt.Printf("Player 3: %v, %v, %v\n", deck[6], deck[7], deck[8])
		} else if i == 9 {
			fmt.Printf("Player 4: %v, %v, %v\n", deck[9], deck[10], deck[11])
		}
	}
}
