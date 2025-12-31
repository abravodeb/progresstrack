package commands

import (
	"fmt"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/abravon/progresstrack/internal/storage"
	"github.com/abravon/progresstrack/internal/ui"
	"github.com/spf13/cobra"
)

var (
	editIDFlag   string
	editTypeFlag string

	// New flags: what to change TO
	newTitleFlag    string
	newCategoryFlag string
	newTypeFlag     string
)

var editCmd = &cobra.Command{
	Use:     "edit",
	Aliases: []string{"update", "modify"},
	Short:   "Edit items or categories",
	Long: `Edit existing items or categories without losing progress history.

Available subcommands:
  item     - Edit an item's fields

Examples:
  # Edit by title
  ptrack edit item "Fire Force" --studio "David Production"

  # Edit by ID and type
  ptrack edit item --id 3 --type anime --episodes 48 --season 2

  # Change title
  ptrack edit item "Fire Force" --new-title "Enen no Shouboutai"

  # Move to different category
  ptrack edit item --id 3 --type anime --category "Netflix Anime"

  # Change item type (warning: may lose type-specific data)
  ptrack edit item --id 3 --type anime --new-type series`,
}

var editItemCmd = &cobra.Command{
	Use:     "item [title]",
	Aliases: []string{"i"},
	Short:   "Edit an item's fields (by title or --id with --type)",
	Args:    cobra.RangeArgs(0, 1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		// Get item (by ID+type or by title)
		var item *models.Item
		var categoryName string

		if editIDFlag != "" && editTypeFlag != "" {
			item, err = store.GetItemByID(editIDFlag, models.ItemType(editTypeFlag))
			if err != nil {
				return err
			}

			// Get category name for display
			itemWithCat, _ := store.GetItemsByType(item.Type)
			for _, it := range itemWithCat {
				if it.ID == item.ID {
					categoryName = it.CategoryName
					break
				}
			}
		} else if len(args) > 0 {
			// Get by title
			items, err := store.GetItems()
			if err != nil {
				return err
			}

			for _, it := range items {
				if it.Title == args[0] {
					item = &it.Item
					categoryName = it.CategoryName
					break
				}
			}

			if item == nil {
				return fmt.Errorf("❌ item '%s' not found", args[0])
			}
		} else {
			return fmt.Errorf("❌ provide item title or use --id with --type")
		}

		oldTitle := item.Title
		oldType := item.Type
		hasChanges := false

		// Apply changes
		if newTitleFlag != "" {
			item.Title = newTitleFlag
			hasChanges = true
		}

		if newCategoryFlag != "" {
			cat, err := store.GetCategoryByName(newCategoryFlag)
			if err != nil {
				return fmt.Errorf("❌ category '%s' not found", newCategoryFlag)
			}
			item.CategoryID = cat.ID
			categoryName = cat.Name
			hasChanges = true
		}

		if newTypeFlag != "" {
			// Warn about type change
			fmt.Printf("\n⚠️  WARNING: Changing item type from '%s' to '%s'\n", oldType, newTypeFlag)
			fmt.Println("⚠️  Type-specific fields may be lost or incompatible!")
			fmt.Print("Continue? (yes/no): ")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "yes" {
				return fmt.Errorf("❌ edit cancelled")
			}

			item.Type = models.ItemType(newTypeFlag)
			clearIncompatibleFields(item)
			hasChanges = true
		}

		// Update type-specific fields (reuse flag logic from add.go)
		typeChanges := updateTypeSpecificFieldsForEdit(item, cmd)
		hasChanges = hasChanges || typeChanges

		if !hasChanges {
			return fmt.Errorf("❌ no changes specified. Use --help to see available flags")
		}

		// Dry-run mode: show what would be changed without executing
		if dryRunFlag {
			fmt.Println()
			fmt.Println(ui.WarningStyle.Render("🔍 DRY RUN MODE - No changes will be made"))
			fmt.Println(ui.Separator("─", 80))
			fmt.Println()

			if oldTitle != item.Title {
				fmt.Printf("  %s %s → %s\n",
					ui.MutedStyle.Render("📝 Title:"),
					ui.MutedStyle.Render(oldTitle),
					ui.BoldStyle.Render(item.Title))
			}

			if oldType != item.Type {
				fmt.Printf("  %s %s → %s\n",
					ui.MutedStyle.Render("📊 Type:"),
					ui.MutedStyle.Render(string(oldType)),
					ui.BoldStyle.Render(string(item.Type)))
			}

			fmt.Println()
			fmt.Println(ui.MutedStyle.Render("Would update the following fields:"))
			fmt.Println()

			emoji := map[models.ItemType]string{
				models.TypeGame:   " ",
				models.TypeBook:   " ",
				models.TypeMovie:  "󰿎 ",
				models.TypeSeries: "󰃽 ",
				models.TypeManga:  " ",
				models.TypeAnime:  " ",
			}

			titleStyle := ui.GetTypeStyle(string(item.Type))
			fmt.Printf("  %s %s\n", emoji[item.Type], titleStyle.Render(item.Title))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📂 Category:"), ui.InfoStyle.Render(categoryName))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📊 Type:"), titleStyle.Render(string(item.Type)))

			// Show type-specific fields (same as below)
			switch item.Type {
			case models.TypeBook:
				if item.Author != "" {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("✍️  Author:"), ui.BoldStyle.Render(item.Author))
				}
				if item.Pages > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📄 Pages:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Pages)))
				}
			case models.TypeAnime:
				if item.Studio != "" {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎨 Studio:"), ui.BoldStyle.Render(item.Studio))
				}
				if item.Episodes > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("󰃽  Episodes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Episodes)))
				}
				if item.Season > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📅 Season:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Season)))
				}
				if item.Year > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📅 Year:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Year)))
				}
			case models.TypeGame:
				if item.Platform != "" {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎮 Platform:"), ui.BoldStyle.Render(item.Platform))
				}
				if item.ReleaseYear > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📅 Year:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.ReleaseYear)))
				}
			case models.TypeSeries:
				if item.Director != "" {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎬 Director:"), ui.BoldStyle.Render(item.Director))
				}
				if item.Episodes > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("󰃽  Episodes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Episodes)))
				}
			case models.TypeMovie:
				if item.Director != "" {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎬 Director:"), ui.BoldStyle.Render(item.Director))
				}
				if item.Duration > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("⏱️  Duration:"), ui.InfoStyle.Render(fmt.Sprintf("%d min", item.Duration)))
				}
			case models.TypeManga:
				if item.Volumes > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📚 Volumes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Volumes)))
				}
				if item.Chapters > 0 {
					fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📖 Chapters:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Chapters)))
				}
			}

			fmt.Println()
			fmt.Println(ui.MutedStyle.Render("💡 Remove --dry-run to actually save these changes"))
			fmt.Println()
			return nil
		}

		// Save changes
		err = store.UpdateItem(item)
		if err != nil {
			return err
		}

		// Success message
		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✨ Item updated successfully!"))
		fmt.Println(ui.Separator("─", 80))
		fmt.Println()

		if oldTitle != item.Title {
			fmt.Printf("  %s %s → %s\n",
				ui.MutedStyle.Render("📝 Title:"),
				ui.MutedStyle.Render(oldTitle),
				ui.BoldStyle.Render(item.Title))
		}

		// Show all current fields
		emoji := map[models.ItemType]string{
			models.TypeGame:   " ",
			models.TypeBook:   " ",
			models.TypeMovie:  "󰿎 ",
			models.TypeSeries: "󰃽 ",
			models.TypeManga:  " ",
			models.TypeAnime:  " ",
		}

		titleStyle := ui.GetTypeStyle(string(item.Type))
		fmt.Printf("  %s %s\n", emoji[item.Type], titleStyle.Render(item.Title))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📂 Category:"), ui.InfoStyle.Render(categoryName))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📊 Type:"), titleStyle.Render(string(item.Type)))

		// Show type-specific fields
		switch item.Type {
		case models.TypeBook:
			if item.Author != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("✍️  Author:"), ui.BoldStyle.Render(item.Author))
			}
			if item.Pages > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📄 Pages:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Pages)))
			}

		case models.TypeAnime:
			if item.Studio != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎨 Studio:"), ui.BoldStyle.Render(item.Studio))
			}
			if item.Episodes > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("󰃽  Episodes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Episodes)))
			}
			if item.Season > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📅 Season:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Season)))
			}
			if item.Year > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📅 Year:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Year)))
			}

		case models.TypeGame:
			if item.Platform != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎮 Platform:"), ui.BoldStyle.Render(item.Platform))
			}
			if item.ReleaseYear > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📅 Year:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.ReleaseYear)))
			}

		case models.TypeSeries:
			if item.Director != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎬 Director:"), ui.BoldStyle.Render(item.Director))
			}
			if item.Episodes > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("󰃽  Episodes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Episodes)))
			}

		case models.TypeMovie:
			if item.Director != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎬 Director:"), ui.BoldStyle.Render(item.Director))
			}
			if item.Duration > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("⏱️  Duration:"), ui.InfoStyle.Render(fmt.Sprintf("%d min", item.Duration)))
			}

		case models.TypeManga:
			if item.Volumes > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📚 Volumes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Volumes)))
			}
			if item.Chapters > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📖 Chapters:"), ui.InfoStyle.Render(fmt.Sprintf("%d", item.Chapters)))
			}
		}

		fmt.Println()
		return nil
	},
}

// Helper: update type-specific fields based on flags
func updateTypeSpecificFieldsForEdit(item *models.Item, cmd *cobra.Command) bool {
	hasChanges := false

	switch item.Type {
	case models.TypeBook:
		if cmd.Flags().Changed("author") {
			item.Author = authorFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("pages") {
			item.Pages = pagesFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("isbn") {
			item.ISBN = isbnFlag
			hasChanges = true
		}

	case models.TypeAnime:
		if cmd.Flags().Changed("studio") {
			item.Studio = studioFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("episodes") {
			item.Episodes = episodesFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("season") {
			item.Season = seasonFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("year") {
			item.Year = yearFlag
			hasChanges = true
		}

	case models.TypeGame:
		if cmd.Flags().Changed("platform") {
			item.Platform = platformFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("release-year") {
			item.ReleaseYear = releaseYearFlag
			hasChanges = true
		}

	case models.TypeSeries:
		if cmd.Flags().Changed("director") {
			item.Director = directorFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("episodes") {
			item.Episodes = episodesFlag
			hasChanges = true
		}

	case models.TypeMovie:
		if cmd.Flags().Changed("director") {
			item.Director = directorFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("duration") {
			item.Duration = durationFlag
			hasChanges = true
		}

	case models.TypeManga:
		if cmd.Flags().Changed("volumes") {
			item.Volumes = volumesFlag
			hasChanges = true
		}
		if cmd.Flags().Changed("chapters") {
			item.Chapters = chaptersFlag
			hasChanges = true
		}
	}

	return hasChanges
}

// Helper: clear incompatible fields when changing type
func clearIncompatibleFields(item *models.Item) {
	// Reset all type-specific fields
	item.Author = ""
	item.Pages = 0
	item.CurrentPage = 0
	item.ISBN = ""
	item.Platform = ""
	item.ReleaseYear = 0
	item.Director = ""
	item.Duration = 0
	item.Episodes = 0
	item.CurrentEp = 0
	item.Volumes = 0
	item.CurrentVol = 0
	item.Chapters = 0
	item.Studio = ""
	item.Season = 0
	item.Year = 0
}

func init() {
	editCmd.AddCommand(editItemCmd)

	// Flags for identifying the item
	editItemCmd.Flags().StringVarP(&editIDFlag, "id", "i", "", "Item ID")
	editItemCmd.Flags().StringVarP(&editTypeFlag, "type", "t", "", "Item type (when using --id)")

	// Flags for changing core fields
	editItemCmd.Flags().StringVar(&newTitleFlag, "new-title", "", "New title for the item")
	editItemCmd.Flags().StringVarP(&newCategoryFlag, "category", "c", "", "Move to this category")
	editItemCmd.Flags().StringVar(&newTypeFlag, "new-type", "", "Change item type (WARNING: may lose data)")

	// Type-specific flags (reuse from add.go)
	// Books
	editItemCmd.Flags().StringVar(&authorFlag, "author", "", "Author name")
	editItemCmd.Flags().IntVar(&pagesFlag, "pages", 0, "Total pages")
	editItemCmd.Flags().StringVar(&isbnFlag, "isbn", "", "ISBN")

	// Games
	editItemCmd.Flags().StringVar(&platformFlag, "platform", "", "Gaming platform")
	editItemCmd.Flags().IntVar(&releaseYearFlag, "release-year", 0, "Release year")

	// Anime
	editItemCmd.Flags().StringVar(&studioFlag, "studio", "", "Animation studio")
	editItemCmd.Flags().IntVar(&episodesFlag, "episodes", 0, "Number of episodes")
	editItemCmd.Flags().IntVar(&seasonFlag, "season", 0, "Season number")
	editItemCmd.Flags().IntVar(&yearFlag, "year", 0, "Release year")

	// Movies/Series
	editItemCmd.Flags().StringVar(&directorFlag, "director", "", "Director")
	editItemCmd.Flags().IntVar(&durationFlag, "duration", 0, "Duration in minutes")

	// Manga
	editItemCmd.Flags().IntVar(&volumesFlag, "volumes", 0, "Number of volumes")
	editItemCmd.Flags().IntVar(&chaptersFlag, "chapters", 0, "Number of chapters")
}
