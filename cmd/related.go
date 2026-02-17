package cmd

import (
	"context"
	"fmt"
	"strings"

	"auxcord/internal/auth"
	"auxcord/internal/ui"

	"github.com/spf13/cobra"
	"github.com/zmb3/spotify/v2"
)

var relatedCmd = &cobra.Command{
	Use:   "related [artist]",
	Short: "Find similar artists by genre",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runRelated,
}

func init() {
	rootCmd.AddCommand(relatedCmd)
}

func runRelated(cmd *cobra.Command, args []string) error {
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

	if len(artist.Genres) == 0 {
		ui.ShowError(fmt.Sprintf("No genre info available for %s to find similar artists.", artist.Name))
		return nil
	}

	// Search by the artist's first genre to find similar artists
	genre := artist.Genres[0]
	genreQuery := fmt.Sprintf("genre:\"%s\"", genre)

	similar, err := client.Search(ctx, genreQuery, spotify.SearchTypeArtist, spotify.Limit(16))
	if err != nil {
		ui.ShowError("Failed to search for similar artists: " + err.Error())
		return nil
	}

	if similar.Artists == nil || len(similar.Artists.Artists) == 0 {
		ui.ShowError("No similar artists found.")
		return nil
	}

	// Filter out the original artist
	var filtered []spotify.FullArtist
	for _, a := range similar.Artists.Artists {
		if strings.ToLower(a.Name) != strings.ToLower(artist.Name) {
			filtered = append(filtered, a)
		}
	}

	fmt.Printf("%s\n\n", ui.HeaderStyle.Render(fmt.Sprintf("Artists similar to %s (%s)", artist.Name, genre)))
	ui.ShowRelatedArtists(filtered)

	return nil
}
