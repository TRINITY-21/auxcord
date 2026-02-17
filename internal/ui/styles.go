package ui

import "github.com/charmbracelet/lipgloss"

var (
	SpotifyGreen = lipgloss.Color("#1DB954")
	Dim          = lipgloss.Color("#666666")
	White        = lipgloss.Color("#FFFFFF")
	Yellow       = lipgloss.Color("#FFFF00")
	Cyan         = lipgloss.Color("#00FFFF")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SpotifyGreen)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(Dim)

	BoldWhite = lipgloss.NewStyle().
			Bold(true).
			Foreground(White)

	AccentStyle = lipgloss.NewStyle().
			Foreground(Cyan)

	ErrorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF0000"))

	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(SpotifyGreen).
			Padding(1, 2)

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(SpotifyGreen).
			MarginBottom(1)
)
