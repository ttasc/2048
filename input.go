package main

import "github.com/ttasc/ttbox"

func handleInput(gs *GameState, evt ttbox.Event) {

	if evt.Type != ttbox.EventKey {
		return
	}

	switch gs.Mode {
	case ModeGameOver:
		handleGameOverInput(gs, evt)
	case ModeWon:
		handleGameWonInput(gs, evt)
	case ModePlaying:
		handlePlayingInput(gs, evt)
	}
}

func handlePlayingInput(gs *GameState, evt ttbox.Event) {

	if evt.Ch == 'r' || evt.Ch == 'R' {
		gs.ResetGame()
		return
	}

	switch evt.Key {
	case ttbox.KeyArrowUp:
		MoveUp(gs)
	case ttbox.KeyArrowDown:
		MoveDown(gs)
	case ttbox.KeyArrowLeft:
		MoveLeft(gs)
	case ttbox.KeyArrowRight:
		MoveRight(gs)
	default:

		switch evt.Ch {
		case 'w', 'W', 'k', 'K':
			MoveUp(gs)
		case 's', 'S', 'j', 'J':
			MoveDown(gs)
		case 'a', 'A', 'h', 'H':
			MoveLeft(gs)
		case 'd', 'D', 'l', 'L':
			MoveRight(gs)
		}
	}
}

func handleGameOverInput(gs *GameState, evt ttbox.Event) {
	if evt.Ch == 'r' || evt.Ch == 'R' {
		gs.ResetGame()
	}
}

func handleGameWonInput(gs *GameState, evt ttbox.Event) {
	switch evt.Ch {
	case 'r', 'R':

		gs.ResetGame()
	case 'c', 'C':

		gs.Continued = true
		gs.Mode = ModePlaying
	}
}
