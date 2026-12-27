package snek

import (
	"image/color"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	boardWidth  = 30
	boardHeight = 18
	tickRate    = 120 * time.Millisecond
)

type Point struct {
	X int
	Y int
}

type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)

type tickMsg time.Time

type Model struct {
	snake    []Point
	apple    Point
	dir      Direction
	nextDir  Direction
	score    int
	paused   bool
	gameOver bool
	won      bool
}

// Colors and styling
// Following the Dracula theme
var (
	bgColor     = lipgloss.Color("#282A36")
	borderColor = lipgloss.Color("#BD93F9")
	textColor   = lipgloss.Color("#F8F8F2")

	tileStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#BD93F9")).Bold(true)

	scoreStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#8BE9FD")).Bold(true)

	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#6272A4"))

	borderStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(borderColor).Background(bgColor)

	backgroundStyle = lipgloss.NewStyle().Background(bgColor)

	appleColors = lipgloss.Blend2D(
		2, 2, 45,
		lipgloss.Color("#FF5555"),
		lipgloss.Color("#FF7979"),
		lipgloss.Color("#E53955"),
	)
)

func InitialModel() Model {
	m := Model{
		snake: []Point{
			{X: 10, Y: 8},
			{X: 9, Y: 8},
			{X: 8, Y: 8},
		},
		dir:     Right,
		nextDir: Right,
	}

	m.spawnApple()
	return m
}

func (m *Model) spawnApple() bool {
	// Find a free 2x2 area for the apple
	for y := 0; y < boardHeight-1; y++ {
		for x := 0; x < boardWidth-1; x++ {
			candidate := Point{X: x, Y: y}

			apple_box := []Point{candidate, {X: x + 1, Y: y}, {X: x, Y: y + 1}, {X: x + 1, Y: y + 1}}

			occupied := false

			for _, cell := range apple_box {
				for _, snake_cell := range m.snake {
					if cell == snake_cell {
						occupied = true
						break
					}
				}

				if occupied {
					break
				}
			}

			// If found a good candidate, use it
			if !occupied {
				m.apple = candidate
				return true
			}
		}
	}

	return false
}

func tick() tea.Cmd {
	return tea.Tick(tickRate, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Start with a 120ms tick to kick things off
func (m Model) Init() tea.Cmd {
	return tick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "w":
			if m.dir != Down {
				m.nextDir = Up
			}

		case "down", "s":
			if m.dir != Up {
				m.nextDir = Down
			}

		case "left", "a":
			if m.dir != Right {
				m.nextDir = Left
			}

		case "right", "d":
			if m.dir != Left {
				m.nextDir = Right
			}

		case "space":
			if !m.gameOver {
				m.paused = !m.paused
			}

		case "r":
			if m.gameOver {
				return InitialModel(), tick()
			}
		}

	case tickMsg:
		if m.paused || m.gameOver {
			return m, tick()
		}

		m.dir = m.nextDir

		head := m.snake[0]
		nextHead := head

		switch m.dir {
		case Up:
			nextHead.Y--
		case Down:
			nextHead.Y++
		case Left:
			nextHead.X--
		case Right:
			nextHead.X++
		}

		// Check Border Collision
		if nextHead.X < 0 || nextHead.X >= boardWidth ||
			nextHead.Y < 0 || nextHead.Y >= boardHeight {
			m.gameOver = true
			return m, tick()
		}

		// Check if in Apple region (2x2)
		// Snake has to grow
		snake_growing := nextHead.X >= m.apple.X && nextHead.X <= m.apple.X+1 &&
			nextHead.Y >= m.apple.Y && nextHead.Y <= m.apple.Y+1

		snake_body := m.snake

		// If not growing, the last cell of the tail moves out of the way
		// So we do not need to count the last cell fro mthe tail in collision check
		if !snake_growing {
			snake_body = m.snake[:len(snake_body)-1]
		}

		// Perform self collision check
		for _, cell := range snake_body {
			// If the new head is touching the snake body, stop the game
			if nextHead == cell {
				m.gameOver = true
				tick()
			}
		}

		// Move snake forward
		m.snake = append([]Point{nextHead}, m.snake...)

		if snake_growing {
			m.score += 10

			if !m.spawnApple() {
				m.gameOver = true
				m.won = true
			}
		} else {
			//The head moves to nextHead and the tail dissapears if not growing
			m.snake = m.snake[:len(m.snake)-1]
		}

		return m, tick()
	}

	return m, nil
}

// Rendering a single cell
// Each cell is 2 cols wide (for visibility)
func renderCell(c color.Color) string {
	return lipgloss.NewStyle().Background(c).Render("  ")
}

func (m Model) renderBoard() string {
	var board strings.Builder

	// Calculate the snake gradient dynamically
	snakeGradient := lipgloss.Blend1D(len(m.snake), lipgloss.Color("#8BE9FD"), lipgloss.Color("#50A9F2"), lipgloss.Color("#6272F5"), lipgloss.Color("#BD93F9"))

	snakeCells := make(map[Point]color.Color)

	for i, point := range m.snake {
		snakeCells[point] = snakeGradient[i]
	}

	// Do the same fro apples
	appleCells := make(map[Point]color.Color)

	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			index := 2*y + x

			appleCells[Point{X: m.apple.X + x, Y: m.apple.Y + y}] = appleColors[index]
		}
	}

	// Render the board
	for y := 0; y < boardHeight; y++ {
		for x := 0; x < boardWidth; x++ {
			p := Point{X: x, Y: y}

			if snakeExists(snakeCells, p) {
				board.WriteString(renderCell(snakeCells[p]))
			} else if appleExists(appleCells, p) {
				board.WriteString(renderCell(appleCells[p]))
			} else {
				board.WriteString(renderCell(bgColor))
			}
		}

		if y < boardHeight-1 {
			board.WriteByte('\n')
		}
	}

	return borderStyle.Render(board.String())
}

func (m Model) View() tea.View {
	return tea.NewView("")
}

// Helpers
func snakeExists(cells map[Point]color.Color, p Point) bool {
	_, ok := cells[p]
	return ok
}

func appleExists(cells map[Point]color.Color, p Point) bool {
	_, ok := cells[p]
	return ok
}
