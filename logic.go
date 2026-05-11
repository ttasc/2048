package main

func slideAndMerge(line [GridSize]uint32) (newLine [GridSize]uint32, score uint32, moved bool) {

	var nonZero []uint32
	for _, val := range line {
		if val != 0 {
			nonZero = append(nonZero, val)
		}
	}

	var merged []uint32
	i := 0
	for i < len(nonZero) {

		if i+1 < len(nonZero) && nonZero[i] == nonZero[i+1] {
			newVal := nonZero[i] * 2
			merged = append(merged, newVal)
			score += newVal
			i += 2
		} else {
			merged = append(merged, nonZero[i])
			i++
		}
	}

	copy(newLine[:], merged)

	for j := range GridSize {
		if line[j] != newLine[j] {
			moved = true
			break
		}
	}

	return newLine, score, moved
}

func reverseLine(line [GridSize]uint32) [GridSize]uint32 {
	var reversed [GridSize]uint32
	for i := range GridSize {
		reversed[i] = line[GridSize-1-i]
	}
	return reversed
}

func MoveLeft(gs *GameState) {
	gs.Moved = false
	for y := range GridSize {
		newLine, score, moved := slideAndMerge(gs.Board[y])
		if moved {
			gs.Board[y] = newLine
			gs.Score += score
			gs.Moved = true
		}
	}
	postMoveChecks(gs)
}

func MoveRight(gs *GameState) {
	gs.Moved = false
	for y := range GridSize {
		reversed := reverseLine(gs.Board[y])
		newLine, score, moved := slideAndMerge(reversed)
		if moved {
			gs.Board[y] = reverseLine(newLine)
			gs.Score += score
			gs.Moved = true
		}
	}
	postMoveChecks(gs)
}

func MoveUp(gs *GameState) {
	gs.Moved = false
	for x := range GridSize {
		var col [GridSize]uint32
		for y := range GridSize {
			col[y] = gs.Board[y][x]
		}

		newLine, score, moved := slideAndMerge(col)
		if moved {
			for y := range GridSize {
				gs.Board[y][x] = newLine[y]
			}
			gs.Score += score
			gs.Moved = true
		}
	}
	postMoveChecks(gs)
}

func MoveDown(gs *GameState) {
	gs.Moved = false
	for x := range GridSize {
		var col [GridSize]uint32
		for y := range GridSize {
			col[y] = gs.Board[y][x]
		}

		reversed := reverseLine(col)
		newLine, score, moved := slideAndMerge(reversed)
		if moved {
			finalCol := reverseLine(newLine)
			for y := range GridSize {
				gs.Board[y][x] = finalCol[y]
			}
			gs.Score += score
			gs.Moved = true
		}
	}
	postMoveChecks(gs)
}

func postMoveChecks(gs *GameState) {
	if !gs.Moved {
		return
	}

	gs.SpawnTile()

	if gs.Score > gs.BestScore {
		gs.BestScore = gs.Score
	}

	CheckWinCondition(gs)
	if gs.Mode != ModeWon {
		CheckGameOver(gs)
	}
}

func CheckWinCondition(gs *GameState) {

	if gs.Mode == ModeWon || gs.Continued {
		return
	}

	for y := range GridSize {
		for x := range GridSize {
			if gs.Board[y][x] == 2048 {
				gs.Mode = ModeWon
				return
			}
		}
	}
}

func CheckGameOver(gs *GameState) {
	if gs.Mode == ModeGameOver {
		return
	}

	for y := range GridSize {
		for x := range GridSize {
			if gs.Board[y][x] == 0 {
				return
			}
		}
	}

	for y := range GridSize {
		for x := range GridSize {
			val := gs.Board[y][x]

			if x < GridSize-1 && gs.Board[y][x+1] == val {
				return
			}

			if y < GridSize-1 && gs.Board[y+1][x] == val {
				return
			}
		}
	}

	gs.Mode = ModeGameOver
}
