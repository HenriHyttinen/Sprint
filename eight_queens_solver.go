package sprint

import (
    "strconv"
    "strings"
)

func EightQueensSolver() string {
    solutions := []string{}
    board := make([]int, 8)
    solve(&solutions, board, 0)
    return strings.Join(solutions, "\n")
}

func solve(solutions *[]string, board []int, col int) {
    if col == 8 {
        *solutions = append(*solutions, boardToString(board))
        return
    }
    for row := 0; row < 8; row++ {
        if isSafe(board, col, row) {
            board[col] = row
            solve(solutions, board, col+1)
        }
    }
}

func isSafe(board []int, col, row int) bool {
    for c := 0; c < col; c++ {
        if board[c] == row || 
            board[c]-c == row-col || 
            board[c]+c == row+col { 
            return false
        }
    }
    return true
}

func boardToString(board []int) string {
    var sb strings.Builder
    for _, row := range board {
        sb.WriteString(strconv.Itoa(row + 1))
    }
    return sb.String()
}