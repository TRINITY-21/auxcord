package cmd

import (
	"context"
	"fmt"

	"auxcord/internal/auth"
	"auxcord/internal/ui"

	"github.com/spf13/cobra"
	"github.com/zmb3/spotify/v2"
)

var albumCmd = &cobra.Command{
	Use:   "album [name]",
	Short: "Get album details and tracklist",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runAlbum,
}

func init() {
	rootCmd.AddCommand(albumCmd)
}

func runAlbum(cmd *cobra.Command, args []string) error {
	query := args[0]
	ui.ShowSearching(query)

	client, err := auth.GetClient()
	if err != nil {
		ui.ShowError(err.Error())
		return nil
	}

	ctx := context.Background()

	results, err := client.Search(ctx, query, spotify.SearchTypeAlbum, spotify.Limit(1))
	if err != nil {
		ui.ShowError("Search failed: " + err.Error())
		return nil
	}

	if results.Albums == nil || len(results.Albums.Albums) == 0 {
		ui.ShowError(fmt.Sprintf("No album found matching \"%s\"", query))
		return nil
	}

	albumID := results.Albums.Albums[0].ID

	fullAlbum, err := client.GetAlbum(ctx, albumID)
	if err != nil {
		ui.ShowError("Failed to get album details: " + err.Error())
		return nil
	}

	ui.ShowAlbumPanel(fullAlbum)
	ui.ShowAlbumTracks(fullAlbum.Tracks.Tracks)

	return nil
}
