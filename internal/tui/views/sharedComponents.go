// Package views
package views

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
)

type Page int

const (
	Landing Page = iota
	Game
	Pause
	Unplayable
	End
)

const (
	appleShape = "🍎 "
	snakeShape = "⬤ "
	emptyShape = " "
)

func titleComponent(Board *board.Board, Apple *apple.Apple, Mode utility.Mode, Timer *utility.Timer) string {
	commands := "WASD/Arrows: Move | P: Pause | Q: Quit"

	score := fmt.Sprintf(
		"Score: %d | Highest: %d",
		Apple.Count,
		Apple.MaxScore,
	)

	if Mode == utility.Timed {
		score += fmt.Sprintf(
			" | Timer: %ds",
			(Timer.GetCurTimer()/time.Second)+1,
		)
	}

	width := Board.OrgWidth - 2

	left := lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Left).
		Width(len(score)).
		Render(score)

	right := lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Right).
		Width(width - len(score)).
		Render(commands)

	return lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Center).
		Width(width).
		Render(left+right) + "\n"
}
