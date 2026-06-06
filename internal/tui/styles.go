package tui

import "github.com/charmbracelet/lipgloss"

var (
	colPrimary = lipgloss.Color("#7D56F4")
	colAccent  = lipgloss.Color("#9F87FF")
	colSuccess = lipgloss.Color("#04B575")
	colWarning = lipgloss.Color("#FFB454")
	colDanger  = lipgloss.Color("#FF5C57")
	colReview  = lipgloss.Color("#5FD7FF")
	colMuted   = lipgloss.Color("#7A7A7A")
	colFg      = lipgloss.Color("#FAFAFA")
	colBgSel   = lipgloss.Color("#3A2D6B")
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colPrimary)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(colMuted)

	helpStyle = lipgloss.NewStyle().
			Foreground(colMuted)

	errStyle = lipgloss.NewStyle().Foreground(colDanger).Bold(true)
	okStyle  = lipgloss.NewStyle().Foreground(colSuccess).Bold(true)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colPrimary).
			Padding(1, 2)

	dimPanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colMuted).
			Padding(1, 2)

	labelStyle = lipgloss.NewStyle().
			Foreground(colMuted).
			Width(12).
			Align(lipgloss.Right).
			MarginRight(2)

	labelFocusedStyle = lipgloss.NewStyle().
				Foreground(colAccent).
				Bold(true).
				Width(12).
				Align(lipgloss.Right).
				MarginRight(2)

	chipStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginRight(1).
			Foreground(colMuted).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colMuted)

	chipActiveStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginRight(1).
			Foreground(colFg).
			Background(colPrimary).
			Bold(true).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colPrimary)
)

func statusStyle(s string) lipgloss.Style {
	switch s {
	case "solved":
		return lipgloss.NewStyle().Foreground(colSuccess).Bold(true)
	case "stuck":
		return lipgloss.NewStyle().Foreground(colDanger).Bold(true)
	case "review":
		return lipgloss.NewStyle().Foreground(colReview).Bold(true)
	case "todo":
		return lipgloss.NewStyle().Foreground(colWarning)
	}
	return lipgloss.NewStyle().Foreground(colMuted)
}
