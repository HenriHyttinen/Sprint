package sprint

import (
	"strconv"
)

func EightQueensSolver() string {
	var solutions []string
	board := make([]int, 8)
	placeQueens(&solutions, board, 0)
	return formatSolutions(solutions)
}

func placeQueens(solutions *[]string, board []int, row int) {
	if row == 8 {
		*solutions = append(*solutions, formatBoard(board))
		return
	}

	for col := 0; col < 8; col++ {
		if isSafe(board, row, col) {
			board[row] = col
			placeQueens(solutions, board, row+1)
		}
	}
}

func isSafe(board []int, row, col int) bool {
	for i := 0; i < row; i++ {
		if board[i] == col ||
			board[i]-col == i-row ||
			board[i]+i == col+row {
			return false
		}
	}
	return true
}

func formatBoard(board []int) string {
	var solution string
	for _, col := range board {
		solution += strconv.Itoa(col + 1)
	}
	return solution
}

func formatSolutions(solutions []string) string {
	returnString := ""
	for _, sol := range solutions {
		returnString += sol + "\n"
	}
	return returnString
}