package main

import (
	"fmt"
	"os"
)

func printBoard(board [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			fmt.Print(board[i][j], " ")
		}
		fmt.Println()
	}
}

func isValid(board [9][9]int, row, col, num int) bool {
	for i := 0; i < 9; i++ {
		if board[row][i] == num {
			return false
		}
	}
	for i := 0; i < 9; i++ {
		if board[i][col] == num {
			return false
		}
	}
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3
	for i:= startRow; i < startRow+3; i++ {
		for j := startCol; j < startCol+3; j++ {
			if board[i][j] == num {
				return false
			}
		}
	}
	return true
}

func solve(board *[9][9]int) bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == 0 {
				for num := 1; num <= 9; num++ {
					if isValid(*board, row, col, num) {
						board[row][col] = num
						if solve(board) {
							return true
						}
						board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

func parseInput(inputs []string) ([9][9]int, error) {
	var board [9][9]int
	if len(inputs) != 9 {
		return board, fmt.Errorf("Error")
	}
	for i := 0; i < 9; i++ {
		if len(inputs[i]) != 9 {
			return board, fmt.Errorf("Error")
		}
		for j := 0; j < 9; j++ {
			c := inputs[i][j]
			if c == '.' {
				board[i][j] = 0
			} else if c >= '1' && c <= '9' {
				board[i][j] = int(c - '0')
			} else {
				return board, fmt.Errorf("Error")
			}
		}
	}
	return board, nil
}

func main() {
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}
	board, err := parseInput(os.Args[1:]) //parseInput
	if err != nil {
		fmt.Println("Error")
		return
	}
	
	if solve(&board) {
		printBoard(board)
	} else {
		fmt.Println("\nError")
	}
}
