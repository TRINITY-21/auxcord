package cmd

import (
	"context"

	"auxcord/internal/auth"
	"auxcord/internal/ui"

	"github.com/spf13/cobra"
	"github.com/zmb3/spotify/v2"
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search across tracks, artists, and albums",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runSearch,
}

func init() {
	rootCmd.AddCommand(searchCmd)
}

func runSearch(cmd *cobra.Command, args []string) error {
	query := args[0]
	ui.ShowSearching(query)

	client, err := auth.GetClient()
	if err != nil {
		ui.ShowError(err.Error())
		return nil
	}

	ctx := context.Background()
	results, err := client.Search(ctx, query, spotify.SearchTypeTrack|spotify.SearchTypeArtist|spotify.SearchTypeAlbum, spotify.Limit(5))
	if err != nil {
		ui.ShowError("Search failed: " + err.Error())
		return nil
	}

	if results.Tracks != nil {
		ui.ShowTrackTable(results.Tracks.Tracks)
	}
	if results.Artists != nil {
		ui.ShowArtistTable(results.Artists.Artists)
	}
	if results.Albums != nil {
		ui.ShowAlbumTable(results.Albums.Albums)
	}

	return nil
}
