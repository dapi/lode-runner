package main

import (
	"fmt"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"
)

func main() {
	// Initialize tcell screen
	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating screen: %v\n", err)
		os.Exit(1)
	}

	if err := screen.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing screen: %v\n", err)
		os.Exit(1)
	}

	// Set default style
	defStyle := tcell.StyleDefault.
		Background(tcell.ColorBlack).
		Foreground(tcell.ColorWhite)
	screen.SetStyle(defStyle)

	// Clear screen
	screen.Clear()

	// Game loop control
	quit := make(chan struct{})

	// Input handling goroutine
	go func() {
		for {
			ev := screen.PollEvent()
			switch ev := ev.(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyCtrlC {
					close(quit)
					return
				}
			case *tcell.EventResize:
				screen.Sync()
			}
		}
	}()

	// Main game loop
	ticker := time.NewTicker(time.Second / 30) // 30 FPS
	defer ticker.Stop()

	for {
		select {
		case <-quit:
			screen.Fini()
			fmt.Println("Thanks for playing Lode Runner!")
			return
		case <-ticker.C:
			// Clear and redraw
			screen.Clear()

			// Draw title
			title := "Lode Runner - Press Ctrl+C to exit"
			width, height := screen.Size()
			x := (width - len(title)) / 2
			y := height / 2

			for i, ch := range title {
				screen.SetContent(x+i, y, ch, nil, defStyle)
			}

			// Show the screen
			screen.Show()
		}
	}
}
