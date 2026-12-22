package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func landingUpdate(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Board.SetBoardDimensions(msg)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "w", "up":
			m.Mode = utility.Default

		case "s", "down":
			m.Mode = utility.Timed

		case "a", "left":
			if m.Board.Level > board.Easy {
				m.Board.SetLevel(m.Board.Level - 1)
			}

		case "d", "right":
			if m.Board.Level < board.SuperHard {
				m.Board.SetLevel(m.Board.Level + 1)
			}

		case "enter":
			m.Board.SetOrgBoardDimensions(
				m.Board.GridHeight+3,
				m.Board.GridWidth*2+2,
			)

			if board.CheckPanelSize(
				m.Board.Height,
				m.Board.Width,
				m.Board.OrgHeight,
				m.Board.OrgWidth,
			) {
				m.Page = views.Game
			} else {
				m.Page = views.Unplayable
			}
		}
	}

	var cmd tea.Cmd
	m.Stopwatch, cmd = m.Stopwatch.Update(msg)

	return m, cmd
}
