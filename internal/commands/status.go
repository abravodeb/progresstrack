package commands

import (
	"fmt"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/abravon/progresstrack/internal/storage"
	"github.com/abravon/progresstrack/internal/ui"
	"github.com/spf13/cobra"
)

var newStatusFlag string

var statusCmd = &cobra.Command{
	Use:     "status [game]",
	Aliases: []string{"st", "s"},
	Short:   "Update or view the status of a game",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		gameTitle := args[0]

		if newStatusFlag == "" {
			// Just show current status
			item, err := store.GetItemByTitle(gameTitle)
			if err != nil {
				return err
			}

			fmt.Println()
			fmt.Println(ui.TitleStyle.Render("🎯 Item Status"))
			fmt.Println(ui.SeparatorHeavy("─", 80))
			fmt.Println()

			titleStyle := ui.GetTypeStyle(string(item.Type))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Title:"), titleStyle.Render(item.Title))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📌 Status:"), getStatusStyled(item.Status))
			fmt.Println()
			return nil
		}

		// Validate status - accept universal states and aliases
		validStatuses := []string{
			string(models.StatusBacklog),
			string(models.StatusInProgress),
			string(models.StatusCompleted),
			string(models.StatusAbandoned),
			// Aliases
			string(models.StatusPlaying),
			string(models.StatusReading),
			string(models.StatusWatching),
			string(models.StatusToRead),
		}
		valid := false
		for _, s := range validStatuses {
			if s == newStatusFlag {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("❌ invalid status. Valid options: %v", validStatuses)
		}

		// Get the item to display current status
		item, _ := store.GetItemByTitle(gameTitle)

		// Dry-run mode: show what would be changed without executing
		if dryRunFlag {
			fmt.Println()
			fmt.Println(ui.WarningStyle.Render("🔍 DRY RUN MODE - No changes will be made"))
			fmt.Println(ui.Separator("─", 80))
			fmt.Println()

			if item != nil {
				titleStyle := ui.GetTypeStyle(string(item.Type))
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Item:"), titleStyle.Render(gameTitle))
				fmt.Printf("  %s %s → %s\n",
					ui.MutedStyle.Render("📌 Status:"),
					getStatusStyled(item.Status),
					getStatusStyled(models.ItemStatus(newStatusFlag)))
			} else {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Item:"), ui.BoldStyle.Render(gameTitle))
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📌 New Status:"), getStatusStyled(models.ItemStatus(newStatusFlag)))
			}

			fmt.Println()
			fmt.Println(ui.MutedStyle.Render("💡 Remove --dry-run to actually update the status"))
			fmt.Println()
			return nil
		}

		// Update status
		err = store.UpdateGameStatus(gameTitle, newStatusFlag)
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✨ Status updated!"))
		fmt.Println(ui.Separator("─", 80))
		fmt.Println()

		if item != nil {
			titleStyle := ui.GetTypeStyle(string(item.Type))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Item:"), titleStyle.Render(gameTitle))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📌 New Status:"), getStatusStyled(models.ItemStatus(newStatusFlag)))
		} else {
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Item:"), ui.BoldStyle.Render(gameTitle))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📌 New Status:"), getStatusStyled(models.ItemStatus(newStatusFlag)))
		}

		fmt.Println()
		return nil
	},
}

func init() {
	statusCmd.Flags().StringVarP(&newStatusFlag, "set", "s", "", "Set new status (backlog, playing, reading, watching, in-progress, completed, abandoned)")
}
