package level

// Position represents a 2D coordinate in the level
type Position struct {
	X int
	Y int
}

// Level represents a game level with all its tiles and metadata
type Level struct {
	Name        string             // Level name from metadata
	Width       int                // Level width in tiles
	Height      int                // Level height in tiles
	Tiles       [][]TileType       // 2D grid of tiles [y][x]
	Holes       map[Position]float64 // Active holes with restore timers (seconds)
	PlayerStart Position           // Player starting position
	EnemyStarts []Position         // Enemy starting positions
	GoldCount   int                // Total gold pieces in level
	HoleTime    float64            // Time for holes to restore (default 5.0)
}

// NewLevel creates a new level with specified dimensions
func NewLevel(width, height int) *Level {
	tiles := make([][]TileType, height)
	for i := range tiles {
		tiles[i] = make([]TileType, width)
	}

	return &Level{
		Width:       width,
		Height:      height,
		Tiles:       tiles,
		Holes:       make(map[Position]float64),
		EnemyStarts: make([]Position, 0),
		GoldCount:   0,
		HoleTime:    5.0, // Default 5 seconds
	}
}

// GetTile returns the tile at the specified position
// Returns TileEmpty if position is out of bounds
func (l *Level) GetTile(x, y int) TileType {
	if !l.IsValidPosition(x, y) {
		return TileEmpty
	}
	return l.Tiles[y][x]
}

// SetTile sets the tile at the specified position
// Does nothing if position is out of bounds
func (l *Level) SetTile(x, y int, tile TileType) {
	if !l.IsValidPosition(x, y) {
		return
	}
	l.Tiles[y][x] = tile
}

// IsValidPosition checks if the given coordinates are within level bounds
func (l *Level) IsValidPosition(x, y int) bool {
	return x >= 0 && x < l.Width && y >= 0 && y < l.Height
}

// DigHole attempts to dig a hole at the specified position
// Returns true if successful, false if tile cannot be dug
func (l *Level) DigHole(x, y int) bool {
	if !l.IsValidPosition(x, y) {
		return false
	}

	tile := l.GetTile(x, y)
	if !tile.IsDiggable() {
		return false
	}

	// Create the hole
	l.SetTile(x, y, TileHole)
	l.Holes[Position{X: x, Y: y}] = l.HoleTime

	return true
}

// UpdateHoles updates all hole timers and restores holes when time expires
// dt is delta time in seconds
// Returns list of positions where holes were restored
func (l *Level) UpdateHoles(dt float64) []Position {
	restored := make([]Position, 0)

	for pos, timer := range l.Holes {
		timer -= dt
		if timer <= 0 {
			// Restore the hole to brick
			l.SetTile(pos.X, pos.Y, TileBrick)
			delete(l.Holes, pos)
			restored = append(restored, pos)
		} else {
			// Update timer
			l.Holes[pos] = timer
		}
	}

	return restored
}

// GetHoleTimer returns the remaining time for a hole at the given position
// Returns 0 if no hole exists at that position
func (l *Level) GetHoleTimer(x, y int) float64 {
	if timer, exists := l.Holes[Position{X: x, Y: y}]; exists {
		return timer
	}
	return 0
}

// IsHole checks if there's an active hole at the given position
func (l *Level) IsHole(x, y int) bool {
	_, exists := l.Holes[Position{X: x, Y: y}]
	return exists
}

// CountGold counts the number of gold tiles remaining in the level
func (l *Level) CountGold() int {
	count := 0
	for y := 0; y < l.Height; y++ {
		for x := 0; x < l.Width; x++ {
			if l.Tiles[y][x] == TileGold {
				count++
			}
		}
	}
	return count
}

// RemoveGold removes gold at the specified position
// Returns true if gold was removed, false otherwise
func (l *Level) RemoveGold(x, y int) bool {
	if l.GetTile(x, y) == TileGold {
		l.SetTile(x, y, TileEmpty)
		return true
	}
	return false
}

// ShowExit reveals the exit tile (typically called when all gold is collected)
// Searches for an exit tile and makes it visible
func (l *Level) ShowExit() {
	// Exit is already in the level, just needs to be revealed
	// In our implementation, exit is visible from the start
	// This method is here for potential future enhancements
	// (e.g., hidden exits that only appear after gold collection)
}
