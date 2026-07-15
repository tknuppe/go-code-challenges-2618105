package gol

func Evolve(board [][]bool) [][]bool {
	var nextStep [][]bool

	for y := 0; y < len(board); y++ {
		nextStep = append(nextStep, make([]bool, len(board[y])))
		for x := 0; x < len(board[y]); x++ {
			if board[y][x] {
				nextStep[y][x] = checkAliveCell(y, x, board)
			} else if !board[y][x] && bringCellToLife(y, x, board) {
				nextStep[y][x] = true
			}
		}
	}

	return nextStep
}

func bringCellToLife(y, x int, board [][]bool) bool {
	aliveCells := countAliveNeighbours(y, x, board)

	if aliveCells == 3 {
		return true
	}

	return false
}

func checkAliveCell(y, x int, board [][]bool) bool {
	aliveCells := countAliveNeighbours(y, x, board)

	if aliveCells < 2 || aliveCells > 3 {
		return false
	}

	return true
}

func countAliveNeighbours(y, x int, board [][]bool) int {
	count := 0

	leftX := x - 1
	frameWidth := 3
	if x == 0 {
		leftX = 0
		frameWidth = 2
	} else if x == len(board[y])-1 {
		frameWidth = 2
	}

	for posX := leftX; posX < leftX+frameWidth; posX++ {
		if posX == len(board[y]) {
			break
		}
		if y > 0 && board[y-1][posX] {
			count++
		}
		if posX != x && board[y][posX] {
			count++
		}
		if y < len(board)-1 && board[y+1][posX] {
			count++
		}
	}

	return count
}
