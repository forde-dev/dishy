package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Color palette
	colorPrimary   = lipgloss.Color("#7DC4E4") // blue
	colorSecondary = lipgloss.Color("#A6DA95") // green
	colorWarning   = lipgloss.Color("#EED49F") // yellow
	colorDanger    = lipgloss.Color("#ED8796") // red
	colorMuted     = lipgloss.Color("#6E738D") // gray
	colorBg        = lipgloss.Color("#1E2030") // dark bg
	colorBorder    = lipgloss.Color("#363A4F") // border

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			PaddingLeft(1)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	focusedPanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorPrimary).
				Padding(0, 1)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			PaddingLeft(1)

	valueStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorSecondary)

	statSummaryStyle = lipgloss.NewStyle().
				Foreground(colorWarning)

	labelStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorDanger).
			Bold(true)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary).
			Background(colorBg).
			Padding(0, 1).
			Width(80).
			Align(lipgloss.Center)

	// Picker overlay styles
	pickerBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPrimary).
			Background(colorBg).
			Padding(1, 2)

	pickerTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPrimary)

	pickerItemStyle = lipgloss.NewStyle().
			Foreground(colorMuted)

	pickerSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorSecondary)

	pickerCursorStyle = lipgloss.NewStyle().
				Foreground(colorPrimary).
				Bold(true)
)
