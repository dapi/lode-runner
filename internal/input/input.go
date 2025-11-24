package input

import "github.com/gdamore/tcell/v2"

// Action represents a game action triggered by user input
type Action int

const (
	ActionNone Action = iota
	ActionLeft
	ActionRight
	ActionUp
	ActionDown
	ActionDigLeft
	ActionDigRight
	ActionPause
	ActionRestart
	ActionQuit
)

// Handler manages keyboard input using tcell
type Handler struct {
	screen tcell.Screen
}

// NewHandler creates a new input handler for the given screen
func NewHandler(screen tcell.Screen) *Handler {
	return &Handler{
		screen: screen,
	}
}

// Poll checks for pending input and returns the corresponding Action
// Maps keys according to the control scheme:
// - Arrow keys / WASD for movement
// - Q/Z for dig left
// - E/X for dig right
// - P/Esc for pause
// - R for restart
// - Ctrl+C for quit
func (h *Handler) Poll() Action {
	ev := h.screen.PollEvent()
	if ev == nil {
		return ActionNone
	}

	switch ev := ev.(type) {
	case *tcell.EventKey:
		// Handle special keys first
		switch ev.Key() {
		case tcell.KeyEscape:
			return ActionPause
		case tcell.KeyLeft:
			return ActionLeft
		case tcell.KeyRight:
			return ActionRight
		case tcell.KeyUp:
			return ActionUp
		case tcell.KeyDown:
			return ActionDown
		case tcell.KeyCtrlC:
			return ActionQuit
		case tcell.KeyRune:
			// Handle character keys
			return h.handleRune(ev.Rune())
		}
	}

	return ActionNone
}

// handleRune processes character key presses
func (h *Handler) handleRune(r rune) Action {
	switch r {
	// Movement - WASD
	case 'a', 'A':
		return ActionLeft
	case 'd', 'D':
		return ActionRight
	case 'w', 'W':
		return ActionUp
	case 's', 'S':
		return ActionDown

	// Digging
	case 'q', 'Q', 'z', 'Z':
		return ActionDigLeft
	case 'e', 'E', 'x', 'X':
		return ActionDigRight

	// Game control
	case 'p', 'P':
		return ActionPause
	case 'r', 'R':
		return ActionRestart

	default:
		return ActionNone
	}
}

// String returns the string representation of an Action
func (a Action) String() string {
	switch a {
	case ActionNone:
		return "None"
	case ActionLeft:
		return "Left"
	case ActionRight:
		return "Right"
	case ActionUp:
		return "Up"
	case ActionDown:
		return "Down"
	case ActionDigLeft:
		return "DigLeft"
	case ActionDigRight:
		return "DigRight"
	case ActionPause:
		return "Pause"
	case ActionRestart:
		return "Restart"
	case ActionQuit:
		return "Quit"
	default:
		return "Unknown"
	}
}
