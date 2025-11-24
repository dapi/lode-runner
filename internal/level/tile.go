package level

// TileType represents different types of tiles in the game
type TileType int

const (
	TileEmpty  TileType = iota // Empty space
	TileBrick                   // # - can dig, restores after time
	TileStone                   // @ - cannot dig, permanent
	TileLadder                  // H - can climb up/down
	TileBar                     // - - can hang and move horizontally
	TileGold                    // $ - collectible item
	TileExit                    // ^ - level exit (appears after all gold collected)
	TileHole                    // Dug hole (temporary)
)

// IsPassable returns true if entities can pass through this tile
func (t TileType) IsPassable() bool {
	switch t {
	case TileEmpty, TileLadder, TileBar, TileGold, TileExit, TileHole:
		return true
	case TileBrick, TileStone:
		return false
	default:
		return false
	}
}

// IsClimbable returns true if entities can climb this tile
func (t TileType) IsClimbable() bool {
	return t == TileLadder
}

// IsDiggable returns true if this tile can be dug by the player
func (t TileType) IsDiggable() bool {
	return t == TileBrick
}

// IsSolid returns true if this tile provides solid ground support
func (t TileType) IsSolid() bool {
	switch t {
	case TileBrick, TileStone:
		return true
	case TileEmpty, TileLadder, TileBar, TileGold, TileExit, TileHole:
		return false
	default:
		return false
	}
}

// CharToTile converts a character from level file to TileType
func CharToTile(ch rune) TileType {
	switch ch {
	case '@':
		return TileStone
	case '#':
		return TileBrick
	case 'H':
		return TileLadder
	case '-':
		return TileBar
	case '$':
		return TileGold
	case '^':
		return TileExit
	case ' ':
		return TileEmpty
	case 'P', 'E': // Player and Enemy start positions are empty tiles
		return TileEmpty
	default:
		return TileEmpty
	}
}

// TileToChar converts a TileType to its display character
func (t TileType) TileToChar() rune {
	switch t {
	case TileEmpty:
		return ' '
	case TileBrick:
		return '#'
	case TileStone:
		return '@'
	case TileLadder:
		return 'H'
	case TileBar:
		return '-'
	case TileGold:
		return '$'
	case TileExit:
		return '^'
	case TileHole:
		return ' '
	default:
		return ' '
	}
}
