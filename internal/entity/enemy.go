package entity

// Enemy represents an enemy guard
type Enemy struct {
	Pos       Position
	StartPos  Position // for respawn after death
	Falling   bool
	Trapped   bool    // trapped in a hole
	TrapTimer float64 // time remaining in trap
	CarryGold bool
	Symbol    rune
}

// NewEnemy creates a new enemy at the specified position
func NewEnemy(x, y int) *Enemy {
	return &Enemy{
		Pos:       Position{X: x, Y: y},
		StartPos:  Position{X: x, Y: y},
		Falling:   false,
		Trapped:   false,
		TrapTimer: 0.0,
		CarryGold: false,
		Symbol:    'E',
	}
}

// GetPosition returns the enemy's current position
func (e *Enemy) GetPosition() Position {
	return e.Pos
}

// SetPosition updates the enemy's position
func (e *Enemy) SetPosition(pos Position) {
	e.Pos = pos
}

// GetSymbol returns the enemy's display symbol
func (e *Enemy) GetSymbol() rune {
	return e.Symbol
}

// Update handles per-frame enemy AI, physics, and state updates
func (e *Enemy) Update(dt float64) {
	// Handle trap timer
	if e.Trapped {
		e.TrapTimer -= dt
		if e.TrapTimer <= 0 {
			e.Trapped = false
			e.TrapTimer = 0
		}
	}

	// AI pathfinding and movement will be implemented with level integration
	// Physics (gravity, falling) will be handled similar to player
}

// Move attempts to move the enemy by the given delta
// Returns true if movement was successful
func (e *Enemy) Move(dx, dy int) bool {
	// Movement logic will be implemented with level collision detection
	// and AI pathfinding integration
	e.Pos.X += dx
	e.Pos.Y += dy
	return true
}

// IsFalling returns whether the enemy is currently falling
func (e *Enemy) IsFalling() bool {
	return e.Falling
}

// SetFalling updates the enemy's falling state
func (e *Enemy) SetFalling(falling bool) {
	e.Falling = falling
}

// IsTrapped returns whether the enemy is currently trapped in a hole
func (e *Enemy) IsTrapped() bool {
	return e.Trapped
}

// SetTrapped traps the enemy in a hole for the specified duration
func (e *Enemy) SetTrapped(duration float64) {
	e.Trapped = true
	e.TrapTimer = duration
}

// IsCarryingGold returns whether the enemy is currently carrying gold
func (e *Enemy) IsCarryingGold() bool {
	return e.CarryGold
}

// SetCarryGold updates the enemy's gold carrying state
func (e *Enemy) SetCarryGold(carry bool) {
	e.CarryGold = carry
}

// DropGold makes the enemy drop any carried gold
func (e *Enemy) DropGold() {
	e.CarryGold = false
}

// Respawn resets the enemy to its starting position
func (e *Enemy) Respawn() {
	e.Pos = e.StartPos
	e.Falling = false
	e.Trapped = false
	e.TrapTimer = 0
	e.DropGold()
}

// GetStartPosition returns the enemy's spawn position
func (e *Enemy) GetStartPosition() Position {
	return e.StartPos
}
