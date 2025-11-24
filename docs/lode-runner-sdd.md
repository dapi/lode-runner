# Lode Runner — Software Design Document

## Метаданные документа

| Параметр | Значение |
|----------|----------|
| Версия | 1.0 |
| Дата | 2025-01-XX |
| Язык разработки | Go |
| Платформа | Terminal (Linux/macOS/Windows) |
| Целевая аудитория | AI-агенты для разработки |

---

## 1. Обзор проекта

### 1.1 Описание игры

**Lode Runner** — классическая аркадная игра-платформер (1983, Douglas E. Smith). Игрок управляет персонажем, который должен собрать всё золото на уровне, избегая врагов (стражей). Главная особенность — возможность копать ямы в полу для ловли врагов или создания проходов.

### 1.2 Цели проекта

- Создать полностью играбельную консольную версию Lode Runner
- Реализовать классические механики оригинальной игры
- Обеспечить кроссплатформенную работу в терминале
- Поддержать загрузку пользовательских уровней

### 1.3 Ключевые особенности

- Текстовая графика (ASCII/Unicode)
- Классический геймплей с копанием ям
- Несколько уровней сложности
- Редактор уровней (опционально)
- Система очков и жизней

---

## 2. Игровые механики

### 2.1 Персонаж игрока

**Возможности:**
- Движение влево/вправо по платформам
- Подъём/спуск по лестницам
- Движение по горизонтальным перекладинам (рукоход)
- Копание ям слева или справа от себя
- Падение вниз при отсутствии опоры

**Ограничения:**
- Не может прыгать
- Не может копать под собой
- Не может копать камень/бетон
- Погибает при столкновении с врагом

### 2.2 Враги (стражи)

**Поведение:**
- Преследуют игрока по кратчайшему пути
- Могут ходить, лазить по лестницам, использовать перекладины
- Падают в выкопанные ямы
- Временно обездвижены в яме
- Выбираются из ямы через время или при восстановлении пола
- Респавнятся в начальной позиции если погибают в восстановившейся яме
- Роняют золото при падении в яму

### 2.3 Элементы уровня

| Символ | Название | Описание |
|--------|----------|----------|
| `█` или `#` | Кирпич | Можно копать, восстанавливается через время |
| `▓` или `@` | Камень | Нельзя копать, непроходимый |
| `H` | Лестница | Можно подниматься/спускаться |
| `-` | Перекладина | Можно двигаться горизонтально (рукоход) |
| `$` | Золото | Нужно собрать для победы |
| `☺` или `P` | Игрок | Управляемый персонаж |
| `☻` или `E` | Враг | Преследует игрока |
| `▒` или `^` | Выход | Появляется после сбора всего золота |
| ` ` | Пустота | Свободное пространство |

### 2.4 Механика копания

1. Игрок нажимает кнопку копания (Q — слева, E — справа)
2. Проверяется: есть ли кирпич в указанном направлении ниже уровня игрока
3. Если да — начинается анимация копания (опционально)
4. Кирпич превращается в пустоту
5. Через N секунд (настраиваемо, ~5 сек) кирпич восстанавливается
6. Если в яме находится персонаж/враг при восстановлении — он погибает

### 2.5 Условия победы и поражения

**Победа на уровне:**
- Собрано всё золото
- Появляется выход (обычно вверху уровня)
- Игрок достигает выхода

**Поражение:**
- Столкновение с врагом
- Застревание в восстановившемся кирпиче

---

## 3. Техническая архитектура

### 3.1 Структура проекта

```
lode-runner/
├── cmd/
│   └── loderunner/
│       └── main.go              # Точка входа
├── internal/
│   ├── game/
│   │   ├── game.go              # Основной игровой цикл
│   │   ├── state.go             # Состояние игры
│   │   └── config.go            # Конфигурация
│   ├── entity/
│   │   ├── player.go            # Логика игрока
│   │   ├── enemy.go             # Логика врагов
│   │   └── entity.go            # Базовый интерфейс
│   ├── level/
│   │   ├── level.go             # Структура уровня
│   │   ├── loader.go            # Загрузка уровней
│   │   ├── tile.go              # Типы тайлов
│   │   └── hole.go              # Логика ям
│   ├── ai/
│   │   └── pathfinding.go       # ИИ врагов (A* или BFS)
│   ├── input/
│   │   └── input.go             # Обработка ввода
│   ├── render/
│   │   ├── renderer.go          # Отрисовка
│   │   └── screen.go            # Работа с терминалом
│   └── audio/
│       └── audio.go             # Звуки (опционально, beep)
├── assets/
│   └── levels/
│       ├── level01.txt          # Файлы уровней
│       ├── level02.txt
│       └── ...
├── go.mod
├── go.sum
└── README.md
```

### 3.2 Зависимости

```go
// go.mod
module github.com/username/lode-runner

go 1.21

require (
    github.com/gdamore/tcell/v2 v2.7.0  // Работа с терминалом
    // или
    github.com/nsf/termbox-go v1.1.1     // Альтернатива
)
```

**Рекомендация:** Использовать `tcell/v2` — более активно поддерживается, лучше работает с Unicode.

### 3.3 Основные интерфейсы

```go
// internal/entity/entity.go
package entity

type Position struct {
    X, Y int
}

type Entity interface {
    GetPosition() Position
    SetPosition(pos Position)
    Update(level *level.Level, dt float64)
    GetSymbol() rune
}

type Movable interface {
    Entity
    Move(dx, dy int, level *level.Level) bool
    CanMove(dx, dy int, level *level.Level) bool
    IsFalling() bool
}
```

```go
// internal/level/tile.go
package level

type TileType int

const (
    TileEmpty TileType = iota
    TileBrick
    TileStone
    TileLadder
    TileBar          // Перекладина
    TileGold
    TileExit
    TileHole         // Выкопанная яма
)

type Tile struct {
    Type      TileType
    HoleTimer float64  // Время до восстановления (для ям)
}

func (t TileType) IsPassable() bool
func (t TileType) IsClimbable() bool
func (t TileType) IsDiggable() bool
func (t TileType) IsSolid() bool
```

```go
// internal/level/level.go
package level

type Level struct {
    Width       int
    Height      int
    Tiles       [][]Tile
    PlayerStart Position
    EnemyStarts []Position
    GoldCount   int
}

func (l *Level) GetTile(x, y int) Tile
func (l *Level) SetTile(x, y int, tile Tile)
func (l *Level) DigHole(x, y int) bool
func (l *Level) UpdateHoles(dt float64)  // Восстановление ям
func (l *Level) IsValidPosition(x, y int) bool
```

### 3.4 Игровой цикл

```go
// internal/game/game.go
package game

const (
    TargetFPS    = 30
    FrameTime    = time.Second / TargetFPS
    HoleRestoreTime = 5.0  // секунд
)

type Game struct {
    screen    *render.Screen
    level     *level.Level
    player    *entity.Player
    enemies   []*entity.Enemy
    state     GameState
    score     int
    lives     int
    levelNum  int
    goldLeft  int
}

type GameState int

const (
    StatePlaying GameState = iota
    StatePaused
    StateWin
    StateLose
    StateMenu
)

func (g *Game) Run() {
    ticker := time.NewTicker(FrameTime)
    lastTime := time.Now()
    
    for g.state != StateQuit {
        select {
        case <-ticker.C:
            now := time.Now()
            dt := now.Sub(lastTime).Seconds()
            lastTime = now
            
            g.HandleInput()
            g.Update(dt)
            g.Render()
        }
    }
}

func (g *Game) Update(dt float64)
func (g *Game) HandleInput()
func (g *Game) Render()
func (g *Game) LoadLevel(num int) error
func (g *Game) CheckCollisions()
func (g *Game) CheckWinCondition()
```

### 3.5 ИИ врагов

```go
// internal/ai/pathfinding.go
package ai

// Враги используют простой BFS для поиска пути к игроку
// с учётом возможности использовать лестницы и перекладины

type PathFinder struct {
    level *level.Level
}

func (pf *PathFinder) FindPath(from, to Position) []Position

// Направление движения для врага
func (pf *PathFinder) GetNextMove(enemy, player Position) (dx, dy int)

// Проверка возможности перехода между клетками
func (pf *PathFinder) CanTraverse(from, to Position) bool
```

**Алгоритм поведения врага:**
1. Каждый тик определить позицию игрока
2. Найти путь (BFS с учётом проходимости)
3. Сделать один шаг в направлении цели
4. Если в яме — ждать или пытаться выбраться
5. Если яма восстановилась — респавн

---

## 4. Формат уровней

### 4.1 Текстовый формат

```
; Комментарий — игнорируется
; Метаданные уровня
NAME=Classic Level 1
AUTHOR=Original
HOLE_TIME=5.0

; Карта уровня (30x16 стандарт)
@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@
@                            @
@  $  H      $    H   $      @
@#####H#################H#####
@     H                 H     @
@  E  H    ------       H  $  @
@#####H####      #######H#####
@     H                 H     @
@  $  H   P        $    H     @
@#####H#################H#####
@     H                 H     @
@     H      $          H  E  @
@#####H#################H#####
@                            @
@  $       $        $        @
@@@@@@@@@@@@@@@@@@@@@@@@@@@@@@
```

### 4.2 Легенда символов в файле

```
@ — камень (неразрушимый)
# — кирпич (можно копать)
H — лестница
- — перекладина (рукоход)
$ — золото
P — стартовая позиция игрока
E — стартовая позиция врага
  — пустое пространство
; — начало комментария
```

### 4.3 Loader

```go
// internal/level/loader.go
package level

func LoadFromFile(path string) (*Level, error)
func ParseMetadata(line string) (key, value string)
func CharToTile(ch rune) TileType
```

---

## 5. Управление

### 5.1 Схема управления

| Клавиша | Действие |
|---------|----------|
| `←` / `A` | Движение влево |
| `→` / `D` | Движение вправо |
| `↑` / `W` | Подъём по лестнице |
| `↓` / `S` | Спуск по лестнице |
| `Q` / `Z` | Копать слева |
| `E` / `X` | Копать справа |
| `P` / `Esc` | Пауза |
| `R` | Рестарт уровня |
| `Ctrl+C` | Выход из игры |

### 5.2 Обработка ввода

```go
// internal/input/input.go
package input

type Action int

const (
    ActionNone Action = iota
    ActionLeft
    ActionRight
    ActionUp
    ActionDown
    ActionDigLeft
    ActionDigRight
    ActionPause
    ActionRestart
    ActionQuit
)

type InputHandler struct {
    screen tcell.Screen
}

func (ih *InputHandler) Poll() Action
```

---

## 6. Рендеринг

### 6.1 Отображение

```go
// internal/render/renderer.go
package render

type Renderer struct {
    screen tcell.Screen
    width  int
    height int
}

// Символы для отображения (Unicode)
var TileSymbols = map[level.TileType]rune{
    level.TileEmpty:  ' ',
    level.TileBrick:  '█',  // или '#'
    level.TileStone:  '▓',  // или '@'
    level.TileLadder: 'H',
    level.TileBar:    '─',  // или '-'
    level.TileGold:   '◆',  // или '$'
    level.TileExit:   '▲',  // или '^'
    level.TileHole:   ' ',
}

const (
    PlayerSymbol = '☺'  // или 'P'
    EnemySymbol  = '☻'  // или 'E'
)

func (r *Renderer) DrawLevel(level *level.Level)
func (r *Renderer) DrawEntity(e entity.Entity)
func (r *Renderer) DrawHUD(score, lives, gold int)
func (r *Renderer) Present()
func (r *Renderer) Clear()
```

### 6.2 Цветовая схема

```go
var Colors = map[string]tcell.Color{
    "player":    tcell.ColorGreen,
    "enemy":     tcell.ColorRed,
    "brick":     tcell.ColorYellow,
    "stone":     tcell.ColorGray,
    "ladder":    tcell.ColorBrown,  // или Yellow
    "bar":       tcell.ColorCyan,
    "gold":      tcell.ColorGold,
    "exit":      tcell.ColorMagenta,
    "hud":       tcell.ColorWhite,
    "background": tcell.ColorBlack,
}
```

---

## 7. Система состояний

### 7.1 Диаграмма состояний

```
┌──────────┐
│  Menu    │
└────┬─────┘
     │ Start
     ▼
┌──────────┐    Pause    ┌──────────┐
│ Playing  │◄───────────►│  Paused  │
└────┬─────┘   Unpause   └──────────┘
     │
     ├── Win ──────►┌──────────┐
     │              │ LevelWin │───► Next Level ───► Playing
     │              └──────────┘
     │
     └── Lose ─────►┌──────────┐
                    │ GameOver │───► Restart ───► Menu
                    └──────────┘
```

### 7.2 Переходы состояний

```go
// internal/game/state.go
package game

type StateManager struct {
    current GameState
    game    *Game
}

func (sm *StateManager) Transition(to GameState)
func (sm *StateManager) CanTransition(to GameState) bool
```

---

## 8. План разработки (для AI-агентов)

### Phase 1: Базовая инфраструктура
**Задачи:**
1. Инициализация проекта Go с модулями
2. Настройка tcell для работы с терминалом
3. Базовый игровой цикл (tick-based)
4. Отрисовка простого текста

**Критерии готовности:**
- Проект компилируется
- Окно терминала захватывается приложением
- Можно выйти по Ctrl+C

### Phase 2: Уровень и тайлы
**Задачи:**
1. Структуры данных для уровня и тайлов
2. Парсер файлов уровней
3. Отрисовка статичного уровня
4. Минимум 3 тестовых уровня

**Критерии готовности:**
- Уровень загружается из файла
- Отображается в терминале
- Разные тайлы имеют разные символы/цвета

### Phase 3: Игрок
**Задачи:**
1. Структура игрока
2. Обработка ввода с клавиатуры
3. Движение влево/вправо
4. Подъём/спуск по лестницам
5. Движение по перекладинам
6. Гравитация (падение)

**Критерии готовности:**
- Игрок перемещается по уровню
- Корректно взаимодействует со всеми типами поверхностей
- Падает при отсутствии опоры

### Phase 4: Копание и ямы
**Задачи:**
1. Механика копания (Q/E)
2. Создание ям в кирпичах
3. Таймер восстановления ям
4. Визуальное отображение ям

**Критерии готовности:**
- Можно копать кирпичи рядом с игроком
- Ямы восстанавливаются через ~5 секунд
- Нельзя копать камень

### Phase 5: Золото и победа
**Задачи:**
1. Сбор золота при наступании
2. Счётчик собранного золота
3. Появление выхода при сборе всего золота
4. Переход на следующий уровень

**Критерии готовности:**
- Золото собирается
- Выход появляется после сбора всего золота
- Игра переходит на следующий уровень

### Phase 6: Враги
**Задачи:**
1. Структура врага
2. Простой ИИ (преследование игрока)
3. Падение врагов в ямы
4. Временное обездвиживание в яме
5. Респавн врагов
6. Коллизия игрок-враг = смерть

**Критерии готовности:**
- Враги преследуют игрока
- Падают в ямы и выбираются
- Убивают игрока при контакте

### Phase 7: UI и polish
**Задачи:**
1. HUD (очки, жизни, уровень)
2. Меню (старт, выход)
3. Экран паузы
4. Экран Game Over
5. Экран победы на уровне

**Критерии готовности:**
- Полный игровой цикл от меню до Game Over
- Информативный интерфейс

### Phase 8: Дополнительно (опционально)
**Задачи:**
1. Редактор уровней
2. Сохранение прогресса
3. Таблица рекордов
4. Звуковые эффекты (terminal beep)
5. Больше уровней

---

## 9. Тестирование

### 9.1 Unit-тесты

```go
// internal/level/level_test.go
func TestTilePassability(t *testing.T)
func TestHoleRestore(t *testing.T)
func TestLevelLoading(t *testing.T)

// internal/entity/player_test.go
func TestPlayerMovement(t *testing.T)
func TestPlayerFalling(t *testing.T)
func TestPlayerDigging(t *testing.T)

// internal/ai/pathfinding_test.go
func TestPathfinding(t *testing.T)
func TestEnemyBehavior(t *testing.T)
```

### 9.2 Интеграционные тесты

- Полный прогон уровня ботом
- Проверка коллизий во всех случаях
- Стресс-тест с большим количеством врагов

---

## 10. Команды для AI-агентов

### Запуск разработки

```bash
# Инициализация проекта
mkdir lode-runner && cd lode-runner
go mod init github.com/username/lode-runner

# Установка зависимостей
go get github.com/gdamore/tcell/v2

# Запуск
go run cmd/loderunner/main.go

# Тесты
go test ./...

# Сборка
go build -o loderunner cmd/loderunner/main.go
```

### Контекст для агента

При передаче задачи AI-агенту, укажите:
1. Текущую фазу разработки
2. Конкретную задачу из списка
3. Ссылку на этот документ как контекст
4. Текущее состояние кодовой базы

**Пример промпта:**
```
Контекст: Разрабатываем консольную игру Lode Runner на Go.
Текущая фаза: Phase 3 (Игрок)
Задача: Реализовать движение по лестницам

Смотри спецификацию: [этот документ]
Текущий код: [приложить файлы]

Требования:
- Игрок поднимается по лестнице при нажатии W/↑
- Игрок спускается по лестнице при нажатии S/↓
- Можно зайти на лестницу с платформы рядом
- На лестнице гравитация не действует
```

---

## 11. Ссылки и ресурсы

- [Оригинальная игра (Wikipedia)](https://en.wikipedia.org/wiki/Lode_Runner)
- [tcell документация](https://github.com/gdamore/tcell)
- [Go Game Development](https://github.com/golang/go/wiki/Projects#game-development)

---

*Документ подготовлен для использования AI-агентами в процессе разработки.*
