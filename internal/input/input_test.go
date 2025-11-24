package input

import (
	"testing"
)

func TestActionString(t *testing.T) {
	tests := []struct {
		action   Action
		expected string
	}{
		{ActionNone, "None"},
		{ActionLeft, "Left"},
		{ActionRight, "Right"},
		{ActionUp, "Up"},
		{ActionDown, "Down"},
		{ActionDigLeft, "DigLeft"},
		{ActionDigRight, "DigRight"},
		{ActionPause, "Pause"},
		{ActionRestart, "Restart"},
		{ActionQuit, "Quit"},
	}

	for _, tt := range tests {
		if got := tt.action.String(); got != tt.expected {
			t.Errorf("Action.String() = %v, want %v", got, tt.expected)
		}
	}
}

func TestHandleRune(t *testing.T) {
	h := &Handler{}

	tests := []struct {
		rune     rune
		expected Action
	}{
		// Movement - lowercase
		{'a', ActionLeft},
		{'d', ActionRight},
		{'w', ActionUp},
		{'s', ActionDown},
		// Movement - uppercase
		{'A', ActionLeft},
		{'D', ActionRight},
		{'W', ActionUp},
		{'S', ActionDown},
		// Digging - left
		{'q', ActionDigLeft},
		{'Q', ActionDigLeft},
		{'z', ActionDigLeft},
		{'Z', ActionDigLeft},
		// Digging - right
		{'e', ActionDigRight},
		{'E', ActionDigRight},
		{'x', ActionDigRight},
		{'X', ActionDigRight},
		// Game control
		{'p', ActionPause},
		{'P', ActionPause},
		{'r', ActionRestart},
		{'R', ActionRestart},
		// Unknown keys
		{'j', ActionNone},
		{'1', ActionNone},
		{' ', ActionNone},
	}

	for _, tt := range tests {
		if got := h.handleRune(tt.rune); got != tt.expected {
			t.Errorf("handleRune(%c) = %v, want %v", tt.rune, got, tt.expected)
		}
	}
}
