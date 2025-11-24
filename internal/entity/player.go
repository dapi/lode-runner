package entity

// Player represents the player character
type Player struct {
	Pos      Position
	Falling  bool
	OnLadder bool
	OnBar    bool
	Symbol   rune
}

// NewPlayer creates a new player at the specified position
func NewPlayer(x, y int) *Player {
	return &Player{
		Pos:      Position{X: x, Y: y},
		Falling:  false,
		OnLadder: false,
		OnBar:    false,
		Symbol:   'P',
	}
}

// GetPosition returns the player's current position
func (p *Player) GetPosition() Position {
	return p.Pos
}

// SetPosition updates the player's position
func (p *Player) SetPosition(pos Position) {
	p.Pos = pos
}

// GetSymbol returns the player's display symbol
func (p *Player) GetSymbol() rune {
	return p.Symbol
}

// Update handles per-frame player physics and state updates
func (p *Player) Update(dt float64) {
	// Physics updates will be implemented when level integration is added
	// This will handle gravity, ladder state, bar state, etc.
}

// Move attempts to move the player by the given delta
// Returns true if movement was successful
func (p *Player) Move(dx, dy int) bool {
	// Movement logic will be implemented with level collision detection
	// For now, store the intended position
	p.Pos.X += dx
	p.Pos.Y += dy
	return true
}

// IsFalling returns whether the player is currently falling
func (p *Player) IsFalling() bool {
	return p.Falling
}

// SetFalling updates the player's falling state
func (p *Player) SetFalling(falling bool) {
	p.Falling = falling
}

// SetOnLadder updates the player's ladder state
func (p *Player) SetOnLadder(onLadder bool) {
	p.OnLadder = onLadder
}

// SetOnBar updates the player's bar state
func (p *Player) SetOnBar(onBar bool) {
	p.OnBar = onBar
}

// IsOnLadder returns whether the player is currently on a ladder
func (p *Player) IsOnLadder() bool {
	return p.OnLadder
}

// IsOnBar returns whether the player is currently on a bar
func (p *Player) IsOnBar() bool {
	return p.OnBar
}
