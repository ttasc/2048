package main

import (
	"math/rand"
	"time"
)

const GridSize = 4

type GameMode int

const (
	ModePlaying GameMode = iota
	ModeGameOver
	ModeWon
)

type GameState struct {
	Board     [GridSize][GridSize]uint32
	Score     uint32
	BestScore uint32
	Mode      GameMode
	Moved     bool
	Continued bool
	rng       *rand.Rand
}

func NewGameState() *GameState {
	gs := &GameState{

		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	gs.ResetGame()
	return gs
}

func (gs *GameState) ResetGame() {
	gs.Board = [GridSize][GridSize]uint32{}
	gs.Score = 0
	gs.Mode = ModePlaying
	gs.Moved = false
	gs.Continued = false

	gs.SpawnTile()
	gs.SpawnTile()
}

func (gs *GameState) SpawnTile() {
	type pos struct {
		x, y int
	}
	var emptyCells []pos

	for y := range GridSize {
		for x := range GridSize {
			if gs.Board[y][x] == 0 {
				emptyCells = append(emptyCells, pos{x, y})
			}
		}
	}

	if len(emptyCells) == 0 {
		return
	}

	idx := gs.rng.Intn(len(emptyCells))
	p := emptyCells[idx]

	val := uint32(2)
	if gs.rng.Intn(10) == 0 {
		val = 4
	}

	gs.Board[p.y][p.x] = val
}
