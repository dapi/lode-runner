# Lode Runner — Quick Reference для AI-агентов

## Быстрый старт

```bash
# 1. Создать проект
mkdir lode-runner && cd lode-runner
go mod init lode-runner
go get github.com/gdamore/tcell/v2

# 2. Структура
mkdir -p cmd/loderunner internal/{game,entity,level,render,input,ai} assets/levels
```

## Минимальный main.go

```go
package main

import (
    "log"
    "github.com/gdamore/tcell/v2"
)

func main() {
    screen, err := tcell.NewScreen()
    if err != nil {
        log.Fatal(err)
    }
    if err := screen.Init(); err != nil {
        log.Fatal(err)
    }
    defer screen.Fini()

    // Game loop
    for {
        screen.Clear()
        
        // Handle input
        if screen.HasPendingEvent() {
            ev := screen.PollEvent()
            switch ev := ev.(type) {
            case *tcell.EventKey:
                if ev.Key() == tcell.KeyCtrlC {
                    return
                }
            }
        }
        
        // Draw something
        drawStr(screen, 0, 0, "Lode Runner - Press Ctrl+C to exit")
        
        screen.Show()
    }
}

func drawStr(s tcell.Screen, x, y int, str string) {
    for i, r := range str {
        s.SetContent(x+i, y, r, nil, tcell.StyleDefault)
    }
}
```

## Ключевые типы данных

```go
// Позиция
type Position struct { X, Y int }

// Тайлы
type TileType int
const (
    Empty TileType = iota
    Brick    // # — можно копать
    Stone    // @ — нельзя копать  
    Ladder   // H — лестница
    Bar      // - — перекладина
    Gold     // $ — золото
)

// Игрок
type Player struct {
    Pos       Position
    IsFalling bool
    IsOnLadder bool
}

// Уровень
type Level struct {
    Width, Height int
    Tiles         [][]TileType
    Holes         map[Position]float64 // позиция -> время до восстановления
}
```

## Физика движения

```go
// Проверка опоры под ногами
func HasSupport(level *Level, x, y int) bool {
    below := level.GetTile(x, y+1)
    current := level.GetTile(x, y)
    
    return below.IsSolid() ||        // Стоит на твёрдом
           current == Ladder ||       // На лестнице
           current == Bar            // На перекладине
}

// Можно ли пройти
func CanMoveTo(level *Level, x, y int) bool {
    tile := level.GetTile(x, y)
    return tile == Empty || tile == Ladder || tile == Bar || tile == Gold
}
```

## Механика копания

```go
func Dig(level *Level, playerX, playerY, direction int) bool {
    // direction: -1 = лево, +1 = право
    digX := playerX + direction
    digY := playerY + 1  // Копаем НИЖЕ уровня игрока
    
    tile := level.GetTile(digX, digY)
    if tile != Brick {
        return false // Можно копать только кирпич
    }
    
    level.SetTile(digX, digY, Empty)
    level.Holes[Position{digX, digY}] = 5.0 // 5 секунд до восстановления
    return true
}
```

## AI врагов (простой)

```go
func GetEnemyMove(level *Level, enemy, player Position) (dx, dy int) {
    // Простейшая логика: двигаться к игроку
    
    if enemy.X < player.X && CanMoveTo(level, enemy.X+1, enemy.Y) {
        return 1, 0
    }
    if enemy.X > player.X && CanMoveTo(level, enemy.X-1, enemy.Y) {
        return -1, 0
    }
    
    // Вертикаль — только по лестницам
    if level.GetTile(enemy.X, enemy.Y) == Ladder {
        if enemy.Y < player.Y {
            return 0, 1
        }
        if enemy.Y > player.Y {
            return 0, -1
        }
    }
    
    return 0, 0
}
```

## Символы отображения

| Тайл | ASCII | Unicode | Цвет |
|------|-------|---------|------|
| Кирпич | `#` | `█` | Yellow |
| Камень | `@` | `▓` | Gray |
| Лестница | `H` | `H` | Brown |
| Перекладина | `-` | `─` | Cyan |
| Золото | `$` | `◆` | Gold |
| Игрок | `P` | `☺` | Green |
| Враг | `E` | `☻` | Red |

## Управление

| Действие | Клавиши |
|----------|---------|
| Влево | ← / A |
| Вправо | → / D |
| Вверх (лестница) | ↑ / W |
| Вниз (лестница) | ↓ / S |
| Копать слева | Q / Z |
| Копать справа | E / X |
| Пауза | P / Esc |
| Выход | Ctrl+C |

## Чеклист для каждой фазы

### Phase 1: Инфраструктура
- [ ] go mod init
- [ ] tcell работает
- [ ] Игровой цикл с FPS контролем
- [ ] Выход по Ctrl+C

### Phase 2: Уровень
- [ ] Структура Level
- [ ] Парсер файлов
- [ ] Отрисовка тайлов
- [ ] 3+ тестовых уровня

### Phase 3: Игрок
- [ ] Движение влево/вправо
- [ ] Лестницы
- [ ] Перекладины
- [ ] Гравитация

### Phase 4: Копание
- [ ] Копание Q/E
- [ ] Создание ям
- [ ] Таймер восстановления

### Phase 5: Золото
- [ ] Сбор золота
- [ ] Счётчик
- [ ] Появление выхода
- [ ] Переход уровня

### Phase 6: Враги
- [ ] Спавн врагов
- [ ] AI преследования
- [ ] Падение в ямы
- [ ] Коллизии

### Phase 7: UI
- [ ] HUD
- [ ] Меню
- [ ] Пауза
- [ ] Game Over

---

## Пример промпта для агента

```
Задача: Реализовать [конкретная функция]

Контекст:
- Проект: консольный Lode Runner на Go + tcell
- Фаза: [номер]
- Текущий код: [файлы]

Требования:
1. [требование 1]
2. [требование 2]

Ограничения:
- Не менять существующие интерфейсы
- Покрыть тестами
```
