package cmd

import (
	"fmt"
	"os"

	"auxcord/internal/auth"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "auxcord",
	Short: "🎧 Auxcord — Spotify CLI",
	Long:  "Search tracks, artists, and albums. Explore discographies, find related artists, and more — all from your terminal.",
}

func Execute() {
	auth.LoadEnv()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
