package entity

// Position represents a 2D coordinate in the game world
type Position struct {
	X int
	Y int
}

// Entity is the base interface for all game objects
type Entity interface {
	GetPosition() Position
	SetPosition(pos Position)
	GetSymbol() rune
}

// Movable extends Entity with movement and physics capabilities
type Movable interface {
	Entity
	Update(dt float64)
	Move(dx, dy int) bool
	IsFalling() bool
}
