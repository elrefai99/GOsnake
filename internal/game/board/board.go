package board

import (
	"math/rand"

	tea "charm.land/bubbletea/v2"
)

type Position struct {
	X int
	Y int
}

type Level int

const (
	Easy Level = iota
	Hard
	SuperHard
)

type Board struct {
	Width      int
	Height     int
	OrgWidth   int
	OrgHeight  int
	GridWidth  int
	GridHeight int
	Level      Level
}

func New() *Board {
	b := &Board{}
	b.SetLevel(Easy)
	return b
}

func (b *Board) SetLevel(level Level) {
	switch level {
	case Easy:
		b.GridWidth = 24
		b.GridHeight = 24
	case Hard:
		b.GridWidth = 55
		b.GridHeight = 55
	case SuperHard:
		b.GridWidth = 100
		b.GridHeight = 100
	default:
		level = Easy
		b.GridWidth = 24
		b.GridHeight = 24
	}

	b.Level = level
}

func (b *Board) LevelName() string {
	switch b.Level {
	case Easy:
		return "Easy"
	case Hard:
		return "Hard"
	case SuperHard:
		return "Super Hard"
	default:
		return "Easy"
	}
}

func (b *Board) GetRandomPos() Position {
	return Position{
		X: rand.Intn(b.GridWidth) + 1,
		Y: rand.Intn(b.GridHeight) + 1,
	}
}

func (b *Board) SetBoardDimensions(dimensions tea.WindowSizeMsg) {
	b.Height = dimensions.Height
	b.Width = dimensions.Width
}

func (b *Board) SetOrgBoardDimensions(height, width int) {
	b.OrgHeight = height
	b.OrgWidth = width
}

func CheckBoundries(pos Position, maxH, maxW int) (xBoundry bool, yBoundry bool) {
	return pos.X < 1 || pos.X > maxW,
		pos.Y < 1 || pos.Y > maxH
}

func CalcRightBoundry(maxW int) int {
	if maxW%2 == 0 {
		return (maxW / 2) - 1
	}

	return maxW / 2
}

func CheckPanelSize(nowH, nowW, orgH, orgW int) bool {
	return nowH >= orgH && nowW >= orgW
}
