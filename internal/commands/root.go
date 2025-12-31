package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Global flag for dry-run mode
	dryRunFlag bool
)

var rootCmd = &cobra.Command{
	Use:   "ptrack",
	Short: "ProgressTrack - Track your progress in games, anime, books, movies, series, and manga",
	Long: `ProgressTrack (formerly GameTrack) is a CLI application that helps you track your progress
across multiple types of content: video games, anime, books, movies, TV series, and manga.

Track your progress like Git commits, organize by categories (consoles, streaming platforms,
genres), and keep a complete history of your journey through your backlog.

🎮 Games   | 🎌 Anime   | 📚 Books   | 🎬 Movies   | 📺 Series   | 📖 Manga

Features:
  • Multi-type support: games, anime, books, movies, series, manga
  • Flexible categories: organize by console, platform, genre, etc.
  • Progress tracking: register your advances like git commits
  • Smart statuses: automatically uses "playing", "watching", "reading"
  • Complete history: review all your progress with the log command
  • Local storage: configurable via PROGRESSTRACK_DB env var
  • Auto-migration: migrates automatically from GameTrack v1.x

Examples:
  # Add anime
  ptrack add category "Crunchyroll" --type anime
  ptrack add item "Demon Slayer" -c "Crunchyroll" -t anime --studio "ufotable"
  ptrack status "Demon Slayer" --set watching
  ptrack add progress --id 1 -m "Episode 19: Hinokami Kagura"
  ptrack log "Demon Slayer"

  # Add book
  ptrack add category "Sci-Fi" --type reading
  ptrack add item "Dune" -c "Sci-Fi" -t book --author "Frank Herbert" --pages 688
  ptrack status "Dune" --set reading
  ptrack add progress --id 1 -m "Chapter 12: Paul in the desert"

  # Legacy commands (still work)
  ptrack add console "Nintendo Switch"
  ptrack add game "Metroid Prime" --console "Nintendo Switch"
  ptrack status "Metroid Prime" --set playing

Version: v2.0.0-alpha
Documentation: https://github.com/abravon/progresstrack`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global persistent flag for dry-run mode
	rootCmd.PersistentFlags().BoolVar(&dryRunFlag, "dry-run", false, "Show what would be done without making any changes")

	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(logCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(editCmd)
	rootCmd.AddCommand(uiCmd)
}
