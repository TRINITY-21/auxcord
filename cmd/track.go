package cmd

import (
	"context"
	"fmt"

	"auxcord/internal/auth"
	"auxcord/internal/ui"

	"github.com/spf13/cobra"
	"github.com/zmb3/spotify/v2"
)

var trackCmd = &cobra.Command{
	Use:   "track [name]",
	Short: "Get track details, duration, and preview link",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runTrack,
}

func init() {
	rootCmd.AddCommand(trackCmd)
}

func runTrack(cmd *cobra.Command, args []string) error {
	query := args[0]
	ui.ShowSearching(query)

	client, err := auth.GetClient()
	if err != nil {
		ui.ShowError(err.Error())
		return nil
	}

	ctx := context.Background()

	results, err := client.Search(ctx, query, spotify.SearchTypeTrack, spotify.Limit(1))
	if err != nil {
		ui.ShowError("Search failed: " + err.Error())
		return nil
	}

	if results.Tracks == nil || len(results.Tracks.Tracks) == 0 {
		ui.ShowError(fmt.Sprintf("No track found matching \"%s\"", query))
		return nil
	}

	track := results.Tracks.Tracks[0]
	ui.ShowTrackPanel(&track)

	return nil
}
