package main

import (
	"fmt"
	"time"

	"github.com/ttasc/ttbox"
)

func main() {

	if err := ttbox.Init(); err != nil {
		fmt.Printf("Lỗi khởi tạo TUI: %v\n", err)
		return
	}

	defer ttbox.Close()

	ttbox.HideCursorFunc()

	state := NewGameState()

	isRunning := true

	for isRunning {

		evt, err := ttbox.PollEventTimeout(100 * time.Millisecond)

		if err == nil {

			if evt.Type == ttbox.EventKey &&
				(evt.Key == ttbox.KeyEscape || evt.Key == ttbox.KeyCtrlC || evt.Ch == 'q' || evt.Ch == 'Q') {
				isRunning = false
			} else {

				handleInput(state, evt)
			}
		}

		RenderGame(state)
	}
}
