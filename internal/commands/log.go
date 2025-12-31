package commands

import (
	"fmt"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/abravon/progresstrack/internal/storage"
	"github.com/abravon/progresstrack/internal/ui"
	"github.com/spf13/cobra"
)

var (
	logIDFlag   string
	logTypeFlag string
)

var logCmd = &cobra.Command{
	Use:     "log [item]",
	Aliases: []string{"history", "h"},
	Short:   "Show progress history for an item (use --id with --type, or provide title)",
	Args:    cobra.RangeArgs(0, 1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		var itemTitle string

		// Determine how to identify the item
		if logIDFlag != "" {
			// Look up item by ID (with optional type filter)
			item, err := store.GetItemByID(logIDFlag, models.ItemType(logTypeFlag))
			if err != nil {
				return err
			}
			itemTitle = item.Title
		} else if len(args) > 0 {
			// Use positional argument as title
			itemTitle = args[0]
		} else {
			return fmt.Errorf("❌ either provide item title or use --id flag")
		}

		// Get item info
		item, err := store.GetItemByTitle(itemTitle)
		if err != nil {
			return err
		}

		// Get progress entries
		progresses, err := store.GetProgressByItem(itemTitle)
		if err != nil {
			return err
		}

		// Get emoji and style based on item type
		typeEmoji := map[models.ItemType]string{
			models.TypeGame:   " ",  // Nerd Font: game controller
			models.TypeAnime:  " ",  // Nerd Font: film
			models.TypeBook:   " ",  // Nerd Font: book
			models.TypeMovie:  "󰿎 ",  // Nerd Font: movie
			models.TypeSeries: "󰃽 ",  // Nerd Font: tv
			models.TypeManga:  " ",  // Nerd Font: manga
		}
		emoji := typeEmoji[item.Type]
		if emoji == "" {
			emoji = " "
		}

		// Title with type color
		titleStyle := ui.GetTypeStyle(string(item.Type))
		titleStr := emoji + titleStyle.Render(item.Title)

		// Status with color
		statusStr := getStatusStyled(item.Status)

		// Print header
		fmt.Println()
		fmt.Println(ui.TitleStyle.Render("󰄉  Progress Log"))
		fmt.Println(ui.SeparatorHeavy("═", 100))
		fmt.Println()
		fmt.Println("  " + titleStr)
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("Status:"), statusStr)
		fmt.Println()
		fmt.Println(ui.SeparatorHeavy("─", 100))

		if len(progresses) == 0 {
			fmt.Println()
			fmt.Println(ui.BoxStyle.Render(
				ui.WarningStyle.Render("  No progress entries yet\n\n") +
					ui.MutedStyle.Render("  Add one with: ") +
					ui.InfoStyle.Render(fmt.Sprintf("ptrack add progress --id <id> --type %s -m \"your message\"", item.Type)),
			))
			fmt.Println()
			return nil
		}

		// Show progress entries (newest first) in boxes
		for i := len(progresses) - 1; i >= 0; i-- {
			p := progresses[i]
			fmt.Println()

			// Date/time header
			dateStr := ui.InfoStyle.Render(fmt.Sprintf(" %s", p.CreatedAt.Format("2006-01-02 15:04:05")))
			fmt.Println("  " + dateStr)

			// Message (with word wrap)
			wrappedMsg := ui.WrapText(p.Message, 95, "  ")
			messageStr := ui.BoldStyle.Render("  " + wrappedMsg)
			fmt.Println(messageStr)

			// Details (if any, with word wrap)
			if p.Details != "" {
				wrappedDetails := ui.WrapText(p.Details, 95, "  ")
				detailsStr := ui.MutedStyle.Render("  " + wrappedDetails)
				fmt.Println(detailsStr)
			}

			fmt.Println(ui.Separator("─", 100))
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render(fmt.Sprintf("  Total entries: %d", len(progresses))))
		fmt.Println()
		return nil
	},
}

func init() {
	logCmd.Flags().StringVarP(&logIDFlag, "id", "i", "", "Item ID (alternative to providing title as argument)")
	logCmd.Flags().StringVarP(&logTypeFlag, "type", "t", "", "Item type when using --id: game, anime, book, movie, series, manga (optional, needed if ID is ambiguous)")
}
