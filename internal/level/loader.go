package level

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LoadFromFile loads a level from a text file
// File format:
// - Lines starting with ; are comments
// - Lines with KEY=VALUE are metadata (NAME, AUTHOR, HOLE_TIME)
// - After metadata, the map is parsed line by line
func LoadFromFile(path string) (*Level, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open level file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	metadata := make(map[string]string)
	inMap := false

	// First pass: read all lines and separate metadata from map
	for scanner.Scan() {
		line := scanner.Text()

		// Skip comments
		if strings.HasPrefix(strings.TrimSpace(line), ";") {
			continue
		}

		// Parse metadata
		if !inMap && strings.Contains(line, "=") {
			key, value := parseMetadata(line)
			if key != "" {
				metadata[key] = value
			}
			continue
		}

		// Empty line after metadata marks start of map
		if !inMap && strings.TrimSpace(line) != "" {
			inMap = true
		}

		if inMap {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading level file: %w", err)
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("no map data found in level file")
	}

	// Determine level dimensions
	height := len(lines)
	width := 0
	for _, line := range lines {
		if len(line) > width {
			width = len(line)
		}
	}

	// Create level
	level := NewLevel(width, height)

	// Apply metadata
	if name, ok := metadata["NAME"]; ok {
		level.Name = name
	}
	if holeTimeStr, ok := metadata["HOLE_TIME"]; ok {
		if holeTime, err := strconv.ParseFloat(holeTimeStr, 64); err == nil {
			level.HoleTime = holeTime
		}
	}

	// Parse map
	goldCount := 0
	for y, line := range lines {
		// Pad line to width if necessary
		if len(line) < width {
			line = line + strings.Repeat(" ", width-len(line))
		}

		for x, ch := range line {
			// Check for special positions
			switch ch {
			case 'P':
				level.PlayerStart = Position{X: x, Y: y}
				level.SetTile(x, y, TileEmpty)
			case 'E':
				level.EnemyStarts = append(level.EnemyStarts, Position{X: x, Y: y})
				level.SetTile(x, y, TileEmpty)
			case '$':
				goldCount++
				level.SetTile(x, y, TileGold)
			default:
				tile := CharToTile(ch)
				level.SetTile(x, y, tile)
				if tile == TileGold {
					goldCount++
				}
			}
		}
	}

	level.GoldCount = goldCount

	return level, nil
}

// parseMetadata extracts key-value pairs from metadata lines
// Format: KEY=VALUE
func parseMetadata(line string) (string, string) {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", ""
	}

	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])

	return key, value
}

// SaveToFile saves a level to a text file (useful for level editor)
func SaveToFile(level *Level, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create level file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	// Write metadata
	if level.Name != "" {
		fmt.Fprintf(writer, "NAME=%s\n", level.Name)
	}
	fmt.Fprintf(writer, "HOLE_TIME=%.1f\n", level.HoleTime)
	fmt.Fprintln(writer) // Empty line before map

	// Write map
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			var ch rune

			// Check for special positions
			if level.PlayerStart.X == x && level.PlayerStart.Y == y {
				ch = 'P'
			} else {
				isEnemy := false
				for _, enemyPos := range level.EnemyStarts {
					if enemyPos.X == x && enemyPos.Y == y {
						ch = 'E'
						isEnemy = true
						break
					}
				}

				if !isEnemy {
					tile := level.GetTile(x, y)
					ch = tile.TileToChar()
				}
			}

			writer.WriteRune(ch)
		}
		writer.WriteRune('\n')
	}

	return writer.Flush()
}

// ValidateLevel performs basic validation on a loaded level
func ValidateLevel(level *Level) error {
	if level.Width <= 0 || level.Height <= 0 {
		return fmt.Errorf("invalid level dimensions: %dx%d", level.Width, level.Height)
	}

	if level.PlayerStart.X < 0 || level.PlayerStart.Y < 0 {
		return fmt.Errorf("player start position not defined")
	}

	if !level.IsValidPosition(level.PlayerStart.X, level.PlayerStart.Y) {
		return fmt.Errorf("player start position out of bounds: %+v", level.PlayerStart)
	}

	if level.GoldCount == 0 {
		return fmt.Errorf("level has no gold to collect")
	}

	// Check for exit
	hasExit := false
	for y := 0; y < level.Height; y++ {
		for x := 0; x < level.Width; x++ {
			if level.GetTile(x, y) == TileExit {
				hasExit = true
				break
			}
		}
		if hasExit {
			break
		}
	}

	if !hasExit {
		return fmt.Errorf("level has no exit")
	}

	return nil
}
