package ui

import "charm.land/lipgloss/v2"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA"))

	sectionHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Underline(true).
				Foreground(lipgloss.Color("#FAFAFA"))

	availableStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575"))

	takenStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF4672"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFBD2E"))

	spinnerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00BCD4"))

	urlStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))

	cachedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Italic(true)
)

const (
	checkMark  = "\u2713"
	crossMark  = "\u2717"
	warnMark   = "\u26A0"
	spinPrefix = " "
)
