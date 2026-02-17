package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/zmb3/spotify/v2"
)

func ShowError(msg string) {
	fmt.Println(ErrorStyle.Render("✗ " + msg))
}

func ShowSearching(query string) {
	fmt.Printf("\n%s Searching for \"%s\"...\n\n", TitleStyle.Render("🔍"), query)
}

func ShowTrackTable(tracks []spotify.FullTrack) {
	if len(tracks) == 0 {
		fmt.Println(SubtitleStyle.Render("  No tracks found."))
		return
	}

	fmt.Println(HeaderStyle.Render("🎵 Tracks"))
	fmt.Println()

	header := fmt.Sprintf("  %-3s  %-35s  %-25s  %-20s  %s",
		SubtitleStyle.Render("#"),
		SubtitleStyle.Render("Title"),
		SubtitleStyle.Render("Artist"),
		SubtitleStyle.Render("Album"),
		SubtitleStyle.Render("Duration"))
	fmt.Println(header)
	fmt.Println(SubtitleStyle.Render("  " + strings.Repeat("─", 95)))

	limit := 10
	if len(tracks) < limit {
		limit = len(tracks)
	}

	for i, t := range tracks[:limit] {
		artists := joinArtists(t.Artists)
		title := truncate(t.Name, 33)
		artist := truncate(artists, 23)
		album := truncate(t.Album.Name, 18)
		dur := formatDuration(t.TimeDuration())

		pop := popularityBar(t.Popularity)

		fmt.Printf("  %-3s  %-35s  %-25s  %-20s  %s  %s\n",
			SubtitleStyle.Render(fmt.Sprintf("%d", i+1)),
			BoldWhite.Render(title),
			AccentStyle.Render(artist),
			SubtitleStyle.Render(album),
			SubtitleStyle.Render(dur),
			pop)
	}
	fmt.Println()
}

func ShowArtistTable(artists []spotify.FullArtist) {
	if len(artists) == 0 {
		fmt.Println(SubtitleStyle.Render("  No artists found."))
		return
	}

	fmt.Println(HeaderStyle.Render("🎤 Artists"))
	fmt.Println()

	header := fmt.Sprintf("  %-3s  %-30s  %-30s  %-12s  %s",
		SubtitleStyle.Render("#"),
		SubtitleStyle.Render("Name"),
		SubtitleStyle.Render("Genres"),
		SubtitleStyle.Render("Followers"),
		SubtitleStyle.Render("Popularity"))
	fmt.Println(header)
	fmt.Println(SubtitleStyle.Render("  " + strings.Repeat("─", 95)))

	limit := 10
	if len(artists) < limit {
		limit = len(artists)
	}

	for i, a := range artists[:limit] {
		name := truncate(a.Name, 28)
		genres := truncate(strings.Join(a.Genres, ", "), 28)
		followers := formatNumber(int(a.Followers.Count))
		pop := popularityBar(a.Popularity)

		fmt.Printf("  %-3s  %-30s  %-30s  %-12s  %s\n",
			SubtitleStyle.Render(fmt.Sprintf("%d", i+1)),
			BoldWhite.Render(name),
			SubtitleStyle.Render(genres),
			AccentStyle.Render(followers),
			pop)
	}
	fmt.Println()
}

func ShowAlbumTable(albums []spotify.SimpleAlbum) {
	if len(albums) == 0 {
		fmt.Println(SubtitleStyle.Render("  No albums found."))
		return
	}

	fmt.Println(HeaderStyle.Render("💿 Albums"))
	fmt.Println()

	header := fmt.Sprintf("  %-3s  %-35s  %-25s  %-6s  %s",
		SubtitleStyle.Render("#"),
		SubtitleStyle.Render("Album"),
		SubtitleStyle.Render("Artist"),
		SubtitleStyle.Render("Year"),
		SubtitleStyle.Render("Tracks"))
	fmt.Println(header)
	fmt.Println(SubtitleStyle.Render("  " + strings.Repeat("─", 85)))

	limit := 10
	if len(albums) < limit {
		limit = len(albums)
	}

	for i, a := range albums[:limit] {
		name := truncate(a.Name, 33)
		artists := truncate(joinSimpleArtists(a.Artists), 23)
		year := ""
		if a.ReleaseDate != "" && len(a.ReleaseDate) >= 4 {
			year = a.ReleaseDate[:4]
		}
		tracks := fmt.Sprintf("%d", a.TotalTracks)

		fmt.Printf("  %-3s  %-35s  %-25s  %-6s  %s\n",
			SubtitleStyle.Render(fmt.Sprintf("%d", i+1)),
			BoldWhite.Render(name),
			AccentStyle.Render(artists),
			SubtitleStyle.Render(year),
			SubtitleStyle.Render(tracks))
	}
	fmt.Println()
}

func ShowArtistPanel(a *spotify.FullArtist) {
	genres := strings.Join(a.Genres, ", ")
	if genres == "" {
		genres = "—"
	}

	content := fmt.Sprintf("%s\n\n%s %s\n%s %s\n%s %s",
		BoldWhite.Render(a.Name),
		TitleStyle.Render("Genres:"),
		genres,
		TitleStyle.Render("Followers:"),
		formatNumber(int(a.Followers.Count)),
		TitleStyle.Render("Popularity:"),
		popularityBar(a.Popularity),
	)

	panel := PanelStyle.Render(content)
	fmt.Println()
	fmt.Println(lipgloss.NewStyle().MarginLeft(2).Render(panel))
	fmt.Println()
}

func ShowAlbumPanel(a *spotify.FullAlbum) {
	artists := joinSimpleArtists(a.Artists)
	year := ""
	if a.ReleaseDate != "" && len(a.ReleaseDate) >= 4 {
		year = a.ReleaseDate[:4]
	}

	content := fmt.Sprintf("%s %s\n%s %s\n\n%s %s\n%s %d tracks\n%s %s",
		BoldWhite.Render(a.Name),
		SubtitleStyle.Render("("+year+")"),
		AccentStyle.Render(artists),
		"",
		TitleStyle.Render("Type:"),
		a.AlbumType,
		TitleStyle.Render("Tracks:"),
		a.Tracks.Total,
		TitleStyle.Render("Popularity:"),
		popularityBar(a.Popularity),
	)

	panel := PanelStyle.Render(content)
	fmt.Println()
	fmt.Println(lipgloss.NewStyle().MarginLeft(2).Render(panel))
	fmt.Println()
}

func ShowAlbumTracks(tracks []spotify.SimpleTrack) {
	if len(tracks) == 0 {
		return
	}

	fmt.Println(HeaderStyle.Render("  📋 Tracklist"))
	fmt.Println()

	for _, t := range tracks {
		dur := formatDuration(t.TimeDuration())
		num := fmt.Sprintf("%2d", t.TrackNumber)
		fmt.Printf("    %s  %s  %s\n",
			SubtitleStyle.Render(num),
			BoldWhite.Render(truncate(t.Name, 45)),
			SubtitleStyle.Render(dur))
	}
	fmt.Println()
}

func ShowTrackPanel(t *spotify.FullTrack) {
	artists := joinArtists(t.Artists)
	dur := formatDuration(t.TimeDuration())

	content := fmt.Sprintf("%s\n%s\n\n%s %s\n%s %s\n%s %d\n%s %s",
		BoldWhite.Render(t.Name),
		AccentStyle.Render(artists),
		TitleStyle.Render("Album:"),
		t.Album.Name,
		TitleStyle.Render("Duration:"),
		dur,
		TitleStyle.Render("Track #:"),
		t.TrackNumber,
		TitleStyle.Render("Popularity:"),
		popularityBar(t.Popularity),
	)

	if t.PreviewURL != "" {
		content += fmt.Sprintf("\n%s %s",
			TitleStyle.Render("Preview:"),
			SubtitleStyle.Render(t.PreviewURL))
	}

	panel := PanelStyle.Render(content)
	fmt.Println()
	fmt.Println(lipgloss.NewStyle().MarginLeft(2).Render(panel))
	fmt.Println()
}

func ShowRelatedArtists(artists []spotify.FullArtist) {
	if len(artists) == 0 {
		fmt.Println(SubtitleStyle.Render("  No related artists found."))
		return
	}

	fmt.Println(HeaderStyle.Render("🔗 Related Artists"))
	fmt.Println()

	limit := 15
	if len(artists) < limit {
		limit = len(artists)
	}

	for i, a := range artists[:limit] {
		genres := truncate(strings.Join(a.Genres, ", "), 40)
		fmt.Printf("  %s  %s  %s\n",
			SubtitleStyle.Render(fmt.Sprintf("%2d", i+1)),
			BoldWhite.Render(truncate(a.Name, 25)),
			SubtitleStyle.Render(genres))
	}
	fmt.Println()
}

// ── Helpers ────────────────────────────────────────────

func joinArtists(artists []spotify.SimpleArtist) string {
	names := make([]string, len(artists))
	for i, a := range artists {
		names[i] = a.Name
	}
	return strings.Join(names, ", ")
}

func joinSimpleArtists(artists []spotify.SimpleArtist) string {
	return joinArtists(artists)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-2] + ".."
}

func formatDuration(d time.Duration) string {
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatNumber(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}

func popularityBar(pop spotify.Numeric) string {
	p := int(pop)
	filled := p / 10
	empty := 10 - filled

	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)

	color := lipgloss.Color("#FF0000")
	if p >= 70 {
		color = SpotifyGreen
	} else if p >= 40 {
		color = Yellow
	}

	return lipgloss.NewStyle().Foreground(color).Render(bar) +
		SubtitleStyle.Render(fmt.Sprintf(" %d", p))
}
