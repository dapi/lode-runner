# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Lode Runner is a classic arcade platformer (1983) being reimplemented as a terminal-based game in Go. The player collects gold while avoiding enemies, using the unique mechanic of digging holes to trap guards or create passages.

**Current Status**: Design phase only - no implementation exists yet. See `docs/lode-runner-sdd.md` for full specification.

## Build Commands

```bash
# Initialize project (first time)
go mod init lode-runner
go get github.com/gdamore/tcell/v2

# Run the game
go run cmd/loderunner/main.go

# Run tests
go test ./...

# Build binary
go build -o loderunner cmd/loderunner/main.go
```

## Architecture

### Project Structure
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
└── assets/levels/             # Level files (.txt format)
```

### Core Dependencies
- `github.com/gdamore/tcell/v2` - Terminal UI library (recommended over termbox-go)

### Key Abstractions

**Entity System**: `entity.Entity` interface with `Position`, `Update()`, `GetSymbol()`. Extended by `Movable` interface for player/enemies.

**Tile System**: `TileType` enum (Empty, Brick, Stone, Ladder, Bar, Gold, Exit, Hole) with methods: `IsPassable()`, `IsClimbable()`, `IsDiggable()`, `IsSolid()`.

**Level Format**: Text files with metadata headers (NAME=, HOLE_TIME=) followed by ASCII map. Symbols: `@`=stone, `#`=brick, `H`=ladder, `-`=bar, `$`=gold, `P`=player start, `E`=enemy start.

### Game Loop
- Target 30 FPS with tick-based updates
- State machine: Menu -> Playing <-> Paused -> Win/Lose
- Holes restore after ~5 seconds (configurable)

## Implementation Phases

Development is structured in 7 phases (see SDD section 8):
1. **Infrastructure** - tcell setup, game loop, input handling
2. **Level** - Tile system, level parser, rendering
3. **Player** - Movement, ladder/bar traversal, gravity
4. **Digging** - Hole creation, restoration timer
5. **Gold** - Collection, exit reveal, level progression
6. **Enemies** - AI pathfinding, collision, respawn
7. **UI** - HUD, menus, game over screens

## Game Mechanics Reference

**Controls**: WASD/arrows for movement, Q/Z dig left, E/X dig right, P/Esc pause

**Digging Rules**:
- Only Brick tiles can be dug
- Dig position is adjacent-and-below player (not directly under)
- Stone cannot be dug

**Enemy Behavior**:
- Chase player using BFS pathfinding
- Fall into holes, become trapped temporarily
- Respawn at start position if killed by restoring hole
- Drop carried gold when falling into holes

# Important

Read all files in @docs directory
