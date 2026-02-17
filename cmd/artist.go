package cmd

import (
	"context"
	"fmt"

	"auxcord/internal/auth"
	"auxcord/internal/ui"

	"github.com/spf13/cobra"
	"github.com/zmb3/spotify/v2"
)

var artistCmd = &cobra.Command{
	Use:   "artist [name]",
	Short: "Get artist details, genres, and albums",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runArtist,
}

func init() {
	rootCmd.AddCommand(artistCmd)
}

func runArtist(cmd *cobra.Command, args []string) error {
	query := args[0]
	ui.ShowSearching(query)

	client, err := auth.GetClient()
	if err != nil {
		ui.ShowError(err.Error())
		return nil
	}

	ctx := context.Background()

	results, err := client.Search(ctx, query, spotify.SearchTypeArtist, spotify.Limit(1))
	if err != nil {
		ui.ShowError("Search failed: " + err.Error())
		return nil
	}

	if results.Artists == nil || len(results.Artists.Artists) == 0 {
		ui.ShowError(fmt.Sprintf("No artist found matching \"%s\"", query))
		return nil
	}

	artist := results.Artists.Artists[0]

	fullArtist, err := client.GetArtist(ctx, artist.ID)
	if err != nil {
		ui.ShowError("Failed to get artist details: " + err.Error())
		return nil
	}

	ui.ShowArtistPanel(fullArtist)

	albums, err := client.GetArtistAlbums(ctx, artist.ID, []spotify.AlbumType{spotify.AlbumTypeAlbum, spotify.AlbumTypeSingle}, spotify.Limit(10))
	if err != nil {
		ui.ShowError("Failed to get albums: " + err.Error())
		return nil
	}

	if albums != nil && len(albums.Albums) > 0 {
		ui.ShowAlbumTable(albums.Albums)
	}

	return nil
}
