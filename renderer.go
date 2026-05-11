package main

import (
	"fmt"

	"github.com/ttasc/ttbox"
)

const (
	CellWidth   = 8
	CellHeight  = 4
	BorderWidth = 1

	BoardTotalWidth = (GridSize * CellWidth) + (GridSize+1)*BorderWidth

	BoardTotalHeight = (GridSize * CellHeight) + (GridSize+1)*BorderWidth
)

const (
	ColorBgBoard   = 238
	ColorBgEmpty   = 236
	ColorTextLight = 255
	ColorTextDark  = 232
	ColorTextDim   = 245
)

func RenderGame(state *GameState) {
	ttbox.Clear()

	drawStatusline(state)
	drawBoard(state)

	switch state.Mode {
	case ModeGameOver:
		drawGameOverBanner()
	case ModeWon:
		drawWinBanner()
	default:
		drawControlsGuide()
	}

	ttbox.Present()
}

func GetBoardOffset() (int, int) {
	termW, termH := ttbox.Size()

	offsetX := (termW - BoardTotalWidth) / 2
	offsetY := (termH - BoardTotalHeight) / 2

	if offsetX < 0 {
		offsetX = 0
	}
	if offsetY < 0 {
		offsetY = 0
	}

	return offsetX, offsetY
}

func drawBoard(state *GameState) {
	offsetX, offsetY := GetBoardOffset()

	for y := range BoardTotalHeight {
		for x := range BoardTotalWidth {
			ttbox.SetCell(offsetX+x, offsetY+y, ' ', ColorBgBoard, ColorBgBoard)
		}
	}

	for gy := range GridSize {
		for gx := range GridSize {
			val := state.Board[gy][gx]
			bg, fg := getCellColor(val)

			cx := offsetX + BorderWidth + gx*(CellWidth+BorderWidth)
			cy := offsetY + BorderWidth + gy*(CellHeight+BorderWidth)

			for cyi := range CellHeight {
				for cxi := range CellWidth {
					ttbox.SetCell(cx+cxi, cy+cyi, ' ', fg, bg)
				}
			}

			if val > 0 {
				strVal := fmt.Sprintf("%d", val)

				textX := cx + (CellWidth-len(strVal))/2
				textY := cy + (CellHeight / 2)

				ttbox.SetAttr(true, false, false, false)
				for i, ch := range strVal {
					ttbox.SetCell(textX+i, textY, ch, fg, bg)
				}
				ttbox.ResetAttr()
			}
		}
	}
}

func getCellColor(val uint32) (bg int, fg int) {
	switch val {
	case 0:
		return ColorBgEmpty, ColorTextLight
	case 2:
		return 230, ColorTextDark
	case 4:
		return 223, ColorTextDark
	case 8:
		return 208, ColorTextLight
	case 16:
		return 202, ColorTextLight
	case 32:
		return 160, ColorTextLight
	case 64:
		return 196, ColorTextLight
	case 128:
		return 220, ColorTextDark
	case 256:
		return 214, ColorTextDark
	case 512:
		return 208, ColorTextLight
	case 1024:
		return 226, ColorTextDark
	case 2048:
		return 228, ColorTextDark
	default:

		return 229, ColorTextDark
	}
}

func drawStatusline(state *GameState) {
	w, _ := ttbox.Size()
	if w == 0 {
		return
	}

	offsetX, offsetY := GetBoardOffset()
	y := max(offsetY-2, 0)

	if offsetY >= 4 {
		ttbox.SetAttr(true, false, false, false)
		ttbox.DrawTextCenter(offsetY-4, " 2 0 4 8 ", 226, ttbox.ColorDefault)
		ttbox.ResetAttr()
	}

	scoreText := fmt.Sprintf(" SCORE: %d ", state.Score)
	bestText := fmt.Sprintf(" BEST: %d ", state.BestScore)

	for i, ch := range scoreText {
		ttbox.SetCell(offsetX+i, y, ch, ColorTextLight, ColorBgBoard)
	}

	bestX := offsetX + BoardTotalWidth - len(bestText)
	for i, ch := range bestText {
		ttbox.SetCell(bestX+i, y, ch, ColorTextLight, ColorBgBoard)
	}
}

func drawControlsGuide() {
	w, h := ttbox.Size()
	if w == 0 || h == 0 {
		return
	}
	guideText := " Move(WASD, arrows)   Reset(R)   Quit(Q, Esc) "
	ttbox.DrawTextCenter(h-2, guideText, ColorTextDim, ttbox.ColorDefault)
}

func drawGameOverBanner() {
	w, h := ttbox.Size()
	if w == 0 || h == 0 {
		return
	}

	ttbox.SetAttr(true, false, false, false)
	ttbox.DrawTextCenter(h-3, " * GAME OVER! * ", 196, ttbox.ColorDefault)
	ttbox.ResetAttr()

	ttbox.DrawTextCenter(h-2, "[R] Try Again   [ESC] Quit ", ColorTextDim, ttbox.ColorDefault)
}

func drawWinBanner() {
	w, h := ttbox.Size()
	if w == 0 || h == 0 {
		return
	}

	ttbox.SetAttr(true, false, false, false)
	ttbox.DrawTextCenter(h-3, " * YOU WIN! 2048! * ", 114, ttbox.ColorDefault)
	ttbox.ResetAttr()

	ttbox.DrawTextCenter(h-2, " [C] Continue Endless Mode   [R] Play Again[ESC] Quit ", ColorTextDim, ttbox.ColorDefault)
}
