package views

import (
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/common-nighthawk/go-figure"
)

func MessageView(
	Board *board.Board,
	BigMsg string,
	SmallMsg string,
	BorderColor tone.Key,
) string {
	return messageBoardComponent(Board, BigMsg, SmallMsg, BorderColor)
}

func messageBoardComponent(
	Board *board.Board,
	BigMsg string,
	SmallMsg string,
	BorderColor tone.Key,
) string {
	contentWidth := max(0, Board.Width-2)
	contentHeight := max(0, Board.Height-2)

	border := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(BorderColor).
		Width(contentWidth).
		Height(contentHeight)

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(tone.Julep).
		Render(figure.NewFigure(BigMsg, "doom", true).String())

	subtitle := lipgloss.NewStyle().
		Foreground(tone.Dew).
		Render(SmallMsg)

	content := title + "\n" + subtitle

	centered := lipgloss.NewStyle().
		Width(contentWidth).
		Height(contentHeight).
		AlignVertical(lipgloss.Center).
		AlignHorizontal(lipgloss.Center).
		Render(content)

	return border.Render(centered)
}
