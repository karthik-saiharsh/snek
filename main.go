package snek

import (
	"time"

	lipgloss "charm.land/lipgloss/v2"
)

const (
	boardWidth  = 30
	boardHeight = 18
	tickRate    = time.Millisecond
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
