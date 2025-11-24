# Lode Runner

A terminal-based implementation of the classic 1983 arcade platformer Lode Runner, written in Go.

## Project Status

**Current Phase**: Infrastructure setup complete. Ready for Phase 1 implementation.

See `docs/lode-runner-sdd.md` for the complete software design document.

## Prerequisites

- Go 1.21 or higher
- Terminal with 256-color support

## Installation

```bash
# Clone the repository
git clone <repository-url>
cd lode-runner

# Download dependencies
go mod download

# Build the game
go build -o loderunner cmd/loderunner/main.go
```

## Running the Game

```bash
# Run directly
go run cmd/loderunner/main.go

# Or run the built binary
./loderunner
```

**Current controls**: Ctrl+C to exit

## Project Structure

```
lode-runner/
├── cmd/loderunner/main.go    # Entry point
├── internal/
│   ├── game/                  # Game loop, state machine, config
│   ├── entity/                # Player and enemy logic
│   ├── level/                 # Level structure, tile types, hole mechanics
│   ├── ai/                    # Enemy pathfinding (BFS)
│   ├── input/                 # Keyboard handling
│   └── render/                # Terminal rendering via tcell
├── assets/levels/             # Level files (.txt format)
├── docs/                      # Design documents
└── go.mod                     # Go module dependencies
```

## Dependencies

- [tcell/v2](https://github.com/gdamore/tcell) - Terminal UI library for rendering and input handling

## Development Phases

1. **Infrastructure** - tcell setup, game loop, input handling ✅
2. **Level** - Tile system, level parser, rendering
3. **Player** - Movement, ladder/bar traversal, gravity
4. **Digging** - Hole creation, restoration timer
5. **Gold** - Collection, exit reveal, level progression
6. **Enemies** - AI pathfinding, collision, respawn
7. **UI** - HUD, menus, game over screens

## Game Mechanics

**Objective**: Collect all gold pieces while avoiding enemies, then reach the exit.

**Controls** (planned):
- WASD or Arrow Keys: Movement
- Q/Z: Dig left
- E/X: Dig right
- P/Esc: Pause

**Unique Feature**: Dig holes in brick platforms to trap enemies or create new paths.

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

## License

Implementation of the classic Lode Runner game for educational purposes.

## References

- Original game by Douglas E. Smith (1983)
- See `docs/lode-runner-sdd.md` for complete technical specification
- See `docs/lode-runner-quickref.md` for quick reference guide
