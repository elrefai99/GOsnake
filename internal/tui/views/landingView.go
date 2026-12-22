package views

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/list"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/common-nighthawk/go-figure"
)

func LandingView(Board *board.Board, Curr utility.Mode) string {
	return landingBoardComponent(Board, Curr)
}

func landingBoardComponent(Board *board.Board, Curr utility.Mode) string {
	border := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(tone.Charple).
		BorderTop(true).
		BorderBottom(true).
		BorderRight(true).
		BorderLeft(true).
		Width(int(Board.Width)).
		Height(int(Board.Height))

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(tone.Julep).
		Render(figure.NewFigure("GOsnake", "doom", true).String())

	instructions := lipgloss.NewStyle().
		Foreground(tone.Dew).
		Render("Select difficulty and game mode")

	level := lipgloss.NewStyle().
		Bold(true).
		Foreground(tone.Sakura).
		Render("Board Level: " + Board.LevelName())

	levelInfo := lipgloss.NewStyle().
		Foreground(tone.Dew).
		Render("A/Left: Previous Level | D/Right: Next Level")

	gameOptions := lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Left).
		Render(
			list.New("Default", "Timed").
				Enumerator(func(items list.Items, index int) string {
					if Curr == utility.Mode(index) {
						return "Pick -> "
					}
					return "       "
				}).
				EnumeratorStyle(
					lipgloss.NewStyle().
						Bold(true).
						Foreground(tone.Charple),
				).
				String(),
		)

	content := title + "\n\n" +
		instructions + "\n\n" +
		level + "\n" +
		levelInfo + "\n\n" +
		gameOptions + "\n\n" +
		"Enter: Start | W/S: Game Mode | Q: Quit"

	return border.Render(
		lipgloss.NewStyle().
			Width(int(Board.Width)).
			Height(Board.Height - 3).
			AlignVertical(lipgloss.Center).
			AlignHorizontal(lipgloss.Center).
			Render(content),
	)
}
