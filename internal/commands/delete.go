package commands

import (
	"fmt"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/abravon/progresstrack/internal/storage"
	"github.com/abravon/progresstrack/internal/ui"
	"github.com/spf13/cobra"
)

var (
	deleteIDFlag   string
	deleteTypeFlag string
	forceFlag      bool
)

var deleteCmd = &cobra.Command{
	Use:     "delete",
	Aliases: []string{"remove", "rm", "del"},
	Short:   "Delete categories, items, or progress entries",
	Long: `Delete categories, items, or progress entries from your collection.

Available subcommands:
  category - Delete a category (must be empty)
  item     - Delete an item (by title or ID)
  progress - Delete a progress entry (by ID)

Examples:
  ptrack delete item "Game Title"              # by title
  ptrack delete item --id 1 --type game        # by ID and type
  ptrack delete category "Old Category"
  ptrack delete progress <progress-id>`,
}

var deleteCategoryCmd = &cobra.Command{
	Use:     "category [name]",
	Aliases: []string{"cat", "c"},
	Short:   "Delete a category (must be empty)",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		categoryName := args[0]

		// Confirm deletion
		if !forceFlag {
			fmt.Printf("\n⚠️  Are you sure you want to delete category '%s'?\n", categoryName)
			fmt.Printf("This action cannot be undone. Type 'yes' to confirm: ")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "yes" {
				fmt.Println("\n❌ Deletion cancelled")
				return nil
			}
		}

		err = store.DeleteCategory(categoryName)
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✅ Category deleted successfully!"))
		fmt.Println()
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🗑️  Deleted:"), ui.BoldStyle.Render(categoryName))
		fmt.Println()

		return nil
	},
}

var deleteItemCmd = &cobra.Command{
	Use:     "item [title]",
	Aliases: []string{"i"},
	Short:   "Delete an item (by title or --id with --type)",
	Args:    cobra.RangeArgs(0, 1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		var itemTitle string
		var useID bool

		// Determine how to identify the item
		if deleteIDFlag != "" {
			useID = true
			// Get item to show title
			item, err := store.GetItemByID(deleteIDFlag, models.ItemType(deleteTypeFlag))
			if err != nil {
				return err
			}
			itemTitle = item.Title
		} else if len(args) > 0 {
			itemTitle = args[0]
		} else {
			return fmt.Errorf("❌ either provide item title or use --id flag with --type")
		}

		// Dry-run mode: show what would be deleted without executing
		if dryRunFlag {
			fmt.Println()
			fmt.Println(ui.WarningStyle.Render("🔍 DRY RUN MODE - No changes will be made"))
			fmt.Println(ui.Separator("─", 80))
			fmt.Println()

			fmt.Printf("  %s %s\n", ui.DangerStyle.Render("Would delete item:"), ui.BoldStyle.Render(itemTitle))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("⚠️  Warning:"), "This would also delete ALL progress entries for this item")

			// Show progress count if available
			progresses, _ := store.GetProgressByItem(itemTitle)
			if len(progresses) > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📊 Progress entries:"), ui.InfoStyle.Render(fmt.Sprintf("%d entries would be deleted", len(progresses))))
			}

			fmt.Println()
			fmt.Println(ui.MutedStyle.Render("💡 Remove --dry-run to actually delete this item"))
			fmt.Println()
			return nil
		}

		// Confirm deletion
		if !forceFlag {
			fmt.Printf("\n⚠️  Are you sure you want to delete item '%s'?\n", itemTitle)
			fmt.Println("⚠️  This will also delete ALL progress entries for this item!")
			fmt.Printf("This action cannot be undone. Type 'yes' to confirm: ")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "yes" {
				fmt.Println("\n❌ Deletion cancelled")
				return nil
			}
		}

		// Delete item
		if useID {
			err = store.DeleteItemByID(deleteIDFlag, models.ItemType(deleteTypeFlag))
		} else {
			err = store.DeleteItem(itemTitle)
		}

		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✅ Item deleted successfully!"))
		fmt.Println()
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🗑️  Deleted:"), ui.BoldStyle.Render(itemTitle))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Note:"), "All progress entries were also deleted")
		fmt.Println()

		return nil
	},
}

var deleteProgressCmd = &cobra.Command{
	Use:     "progress [progress-id]",
	Aliases: []string{"p"},
	Short:   "Delete a progress entry by its ID",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		progressID := args[0]

		// Confirm deletion
		if !forceFlag {
			fmt.Printf("\n⚠️  Are you sure you want to delete this progress entry?\n")
			fmt.Printf("This action cannot be undone. Type 'yes' to confirm: ")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "yes" {
				fmt.Println("\n❌ Deletion cancelled")
				return nil
			}
		}

		err = store.DeleteProgress(progressID)
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✅ Progress entry deleted successfully!"))
		fmt.Println()
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🗑️  Deleted:"), ui.BoldStyle.Render(progressID))
		fmt.Println()

		return nil
	},
}

func init() {
	// Add subcommands
	deleteCmd.AddCommand(deleteCategoryCmd)
	deleteCmd.AddCommand(deleteItemCmd)
	deleteCmd.AddCommand(deleteProgressCmd)

	// Flags for delete item
	deleteItemCmd.Flags().StringVarP(&deleteIDFlag, "id", "i", "", "Item ID")
	deleteItemCmd.Flags().StringVarP(&deleteTypeFlag, "type", "t", "", "Item type when using --id: game, anime, book, movie, series, manga")

	// Force flag (skip confirmation)
	deleteCmd.PersistentFlags().BoolVarP(&forceFlag, "force", "f", false, "Skip confirmation prompt")
}
