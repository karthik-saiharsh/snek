package main

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	tickRate = 120 * time.Millisecond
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
	width    int
	height   int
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
	return Model{}
}

func (m *Model) spawnApple() bool {
	var candidates []Point

	occupied := make(map[Point]bool)
	for _, cell := range m.snake {
		occupied[cell] = true
	}

	for y := 0; y < m.height-1; y++ {
		for x := 0; x < m.width-1; x++ {
			if occupied[Point{x, y}] ||
				occupied[Point{x + 1, y}] ||
				occupied[Point{x, y + 1}] ||
				occupied[Point{x + 1, y + 1}] {
				continue
			}

			candidates = append(candidates, Point{x, y})
		}
	}

	if len(candidates) == 0 {
		return false
	}

	m.apple = candidates[rand.IntN(len(candidates))]
	return true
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
				m.resetGame()
				return m, tick()
			}
		}

	case tickMsg:

		if m.gameOver {
			return m, nil
		}

		if m.paused || len(m.snake) == 0 {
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
		if nextHead.X < 0 || nextHead.X >= m.width ||
			nextHead.Y < 0 || nextHead.Y >= m.height {
			m.gameOver = true
			return m, nil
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
				return m, nil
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

		if m.gameOver {
			return m, nil
		}

		return m, tick()

	case tea.WindowSizeMsg:
		m.width = (msg.Width - 6) / 2
		m.height = msg.Height - 8

		if m.width < 4 {
			m.width = 4
		}
		if m.height < 2 {
			m.height = 2
		}

		// Initialize after receiving the terminal dimensions.
		if len(m.snake) == 0 {
			m.resetGame()
			return m, nil
		}

		// Reset if shrinking the terminal puts the snake outside.
		for _, p := range m.snake {
			if p.X >= m.width || p.Y >= m.height {
				m.resetGame()
				return m, nil
			}
		}

		// Replace the apple if it no longer fits.
		if m.apple.X+1 >= m.width || m.apple.Y+1 >= m.height {
			if !m.spawnApple() {
				m.gameOver = true
				m.won = true
			}
		}

		return m, nil
	}

	return m, nil
}

// Rendering a single cell
// Each cell is 2 cols wide (for visibility)
func renderCell(c color.Color) string {
	return lipgloss.NewStyle().Background(c).Render("  ")
}

func (m Model) renderBoard() string {

	if len(m.snake) == 0 {
		return ""
	}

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
	for y := 0; y < m.height; y++ {
		for x := 0; x < m.width; x++ {
			p := Point{X: x, Y: y}

			if snakeExists(snakeCells, p) {
				board.WriteString(renderCell(snakeCells[p]))
			} else if appleExists(appleCells, p) {
				board.WriteString(renderCell(appleCells[p]))
			} else {
				board.WriteString(renderCell(bgColor))
			}
		}

		if y < m.height-1 {
			board.WriteByte('\n')
		}
	}

	return borderStyle.Render(board.String())
}

func (m Model) View() tea.View {
	header := lipgloss.JoinHorizontal(lipgloss.Left, tileStyle.Render("S N A K E"), scoreStyle.Render(fmt.Sprintf("    SCORE: %d", m.score)))

	footer := helpStyle.Render(
		"WASD / ARROWS: MOVE     SPACE: PAUSE     Q: QUIT",
	)

	if m.paused {
		footer = tileStyle.Render("PAUSED - PRESS SPACE TO RESUME")
	}

	if m.gameOver {
		if m.won {
			footer = tileStyle.Render("YOU WIN! - PRESS R TO PLAY AGAIN")
		} else {
			footer = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF5555")).
				Bold(true).
				Render("GAME OVER - PRESS R TO RESTART")
		}
	}

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		m.renderBoard(),
		"",
		footer,
	)

	screen := lipgloss.NewStyle().
		Background(bgColor).
		Foreground(textColor).
		Padding(1, 2).
		Render(content)

	view := tea.NewView(screen)
	view.AltScreen = true

	return view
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

func (m *Model) resetGame() {
	x, y := m.width/2, m.height/2

	m.snake = []Point{
		{X: x, Y: y},
		{X: x - 1, Y: y},
		{X: x - 2, Y: y},
	}

	m.dir = Right
	m.nextDir = Right
	m.score = 0
	m.paused = false
	m.gameOver = false
	m.won = false
	m.spawnApple()
}

// Main
func main() {
	p := tea.NewProgram(InitialModel())

	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
