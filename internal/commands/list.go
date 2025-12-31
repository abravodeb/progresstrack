package commands

import (
	"fmt"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/abravon/progresstrack/internal/storage"
	"github.com/abravon/progresstrack/internal/ui"
	"github.com/spf13/cobra"
)

var (
	consoleFilterFlag  string
	statusFilterFlag   string
	typeFilterFlag     string
	categoryFilterFlag string
	showAllFlag        bool
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "l"},
	Short:   "List your content by type",
	Long: `List your content: anime, books, movies, series, manga, games, etc.

Direct type commands:
  anime      - List all anime
  books      - List all books
  movies     - List all movies
  series     - List all TV series
  manga      - List all manga
  games      - List all games (legacy)

General commands:
  categories - List all categories
  items      - List all items
  --all      - Show everything you're tracking

Legacy commands (still supported):
  consoles   - List gaming categories`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if showAllFlag {
			return showAllItems()
		}
		return cmd.Help()
	},
}

var listConsolesCmd = &cobra.Command{
	Use:     "consoles",
	Aliases: []string{"c", "console", "platforms"},
	Short:   "List all consoles",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		consoles, err := store.GetConsoles()
		if err != nil {
			return err
		}

		if len(consoles) == 0 {
			fmt.Println("📭 No consoles found.")
			fmt.Println("💡 Add one with: ptrack add console <name>")
			return nil
		}

		fmt.Println()
		fmt.Println(ui.TitleStyle.Render(" Your Consoles"))
		fmt.Println(ui.SeparatorHeavy("━", 80))
		for _, c := range consoles {
			fmt.Printf("  %s %-30s %s %s\n",
				ui.InfoStyle.Render("📱"),
				ui.BoldStyle.Render(c.Name),
				ui.MutedStyle.Render("📅"),
				ui.MutedStyle.Render(c.CreatedAt.Format("2006-01-02")))
		}
		fmt.Println(ui.Separator("━", 80))
		fmt.Printf("\n  %s %s\n\n", ui.MutedStyle.Render("📊 Total:"), ui.SuccessStyle.Render(fmt.Sprintf("%d console(s)", len(consoles))))
		return nil
	},
}

var listGamesCmd = &cobra.Command{
	Use:     "games",
	Aliases: []string{"g", "game"},
	Short:   "List all games",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listByType(models.TypeGame, "🎮 Your Games", statusFilterFlag)
	},
}

// NEW GENERIC COMMANDS

var listCategoriesCmd = &cobra.Command{
	Use:     "categories",
	Aliases: []string{"cat"},
	Short:   "List all categories",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		var categories []models.Category
		if typeFilterFlag != "" {
			categories, err = store.GetCategoriesByType(typeFilterFlag)
		} else {
			categories, err = store.GetCategories()
		}

		if err != nil {
			return err
		}

		if len(categories) == 0 {
			fmt.Println("📭 No categories found.")
			fmt.Println("💡 Add one with: ptrack add category <name> --type <type>")
			return nil
		}

		typeEmoji := map[string]string{
			"gaming":   "🎮",
			"anime":    "🎌",
			"reading":  "📚",
			"watching": "🎬",
			"manga":    "📖",
		}

		fmt.Println()
		fmt.Println(ui.TitleStyle.Render("📁 Your Categories"))
		fmt.Println(ui.SeparatorHeavy("━", 80))
		for _, c := range categories {
			emoji := typeEmoji[c.Type]
			if emoji == "" {
				emoji = "📂"
			}
			typeStyle := ui.GetTypeStyle(c.Type)
			fmt.Printf("  %s %-30s %s %-10s %s %s\n",
				emoji,
				ui.BoldStyle.Render(c.Name),
				ui.MutedStyle.Render("📂"),
				typeStyle.Render(c.Type),
				ui.MutedStyle.Render("📅"),
				ui.MutedStyle.Render(c.CreatedAt.Format("2006-01-02")))
		}
		fmt.Println(ui.Separator("━", 80))
		fmt.Printf("\n  %s %s\n\n", ui.MutedStyle.Render("📊 Total:"), ui.SuccessStyle.Render(fmt.Sprintf("%d category(ies)", len(categories))))
		return nil
	},
}

var listItemsCmd = &cobra.Command{
	Use:     "items",
	Aliases: []string{"i"},
	Short:   "List all items",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		var items []models.ItemWithCategory

		// Get items based on filters
		if typeFilterFlag != "" {
			items, err = store.GetItemsByType(models.ItemType(typeFilterFlag))
		} else if categoryFilterFlag != "" {
			items, err = store.GetItemsByCategory(categoryFilterFlag)
		} else {
			items, err = store.GetItems()
		}

		if err != nil {
			return err
		}

		// Filter by status if specified
		if statusFilterFlag != "" {
			filtered := make([]models.ItemWithCategory, 0)
			for _, item := range items {
				if string(item.Status) == statusFilterFlag {
					filtered = append(filtered, item)
				}
			}
			items = filtered
		}

		if len(items) == 0 {
			fmt.Println("📭 No items found.")
			fmt.Println("💡 Add one with: ptrack add item <title> -c <category> -t <type>")
			return nil
		}

		typeEmoji := map[models.ItemType]string{
			models.TypeGame:   "🎮",
			models.TypeAnime:  "🎌",
			models.TypeBook:   "📚",
			models.TypeMovie:  "🎬",
			models.TypeSeries: "📺",
			models.TypeManga:  "📖",
		}

		fmt.Println()
		fmt.Println(ui.TitleStyle.Render("🎯 Your Items"))
		fmt.Println(ui.SeparatorHeavy("━", 100))
		for _, item := range items {
			typeIcon := typeEmoji[item.Type]
			statusIcon := getStatusIconColored(item.Status)

			titleStyle := ui.GetTypeStyle(string(item.Type))
			fmt.Printf("  %s %s %-30s %s %-20s %s\n",
				typeIcon,
				statusIcon,
				titleStyle.Render(item.Title),
				ui.MutedStyle.Render("📂"),
				ui.InfoStyle.Render(item.CategoryName),
				getStatusStyled(item.Status),
			)
		}
		fmt.Println(ui.Separator("━", 100))
		fmt.Printf("\n  %s %s\n\n", ui.MutedStyle.Render("📊 Total:"), ui.SuccessStyle.Render(fmt.Sprintf("%d item(s)", len(items))))
		return nil
	},
}

// Helper function to show all items grouped by type
func showAllItems() error {
	store, err := storage.NewStore()
	if err != nil {
		return err
	}

	items, err := store.GetItems()
	if err != nil {
		return err
	}

	if len(items) == 0 {
		fmt.Println("📭 No items found.")
		return nil
	}

	// Group by type
	grouped := make(map[models.ItemType][]models.ItemWithCategory)
	for _, item := range items {
		grouped[item.Type] = append(grouped[item.Type], item)
	}

	typeOrder := []models.ItemType{models.TypeAnime, models.TypeGame, models.TypeBook, models.TypeMovie, models.TypeSeries, models.TypeManga}
	typeNames := map[models.ItemType]string{
		models.TypeAnime:  "🎌 Anime",
		models.TypeGame:   "🎮 Games",
		models.TypeBook:   "📚 Books",
		models.TypeMovie:  "🎬 Movies",
		models.TypeSeries: "📺 Series",
		models.TypeManga:  "📖 Manga",
	}

	fmt.Println()
	fmt.Println(ui.TitleStyle.Render("🌟 All Your Content"))
	fmt.Println(ui.SeparatorHeavy("═", 100))

	for _, itemType := range typeOrder {
		typeItems := grouped[itemType]
		if len(typeItems) == 0 {
			continue
		}

		sectionTitle := fmt.Sprintf("%s (%d)", typeNames[itemType], len(typeItems))
		fmt.Println()
		fmt.Println(ui.SubtitleStyle.Render(sectionTitle))
		fmt.Println(ui.Separator("─", 100))

		for idx, item := range typeItems {
			statusIcon := getStatusIconColored(item.Status)
			// Use simple sequential number
			itemNum := idx + 1
			idStr := ui.IDStyle.Render(fmt.Sprintf("[%d]", itemNum))
			titleStyle := ui.GetTypeStyle(string(itemType))
			fmt.Printf("  %s %s %-35s %s %-20s\n",
				idStr,
				statusIcon,
				titleStyle.Render(item.Title),
				ui.MutedStyle.Render("📂"),
				ui.InfoStyle.Render(item.CategoryName))
		}
	}

	fmt.Println()
	fmt.Println(ui.SeparatorHeavy("═", 100))
	fmt.Printf("\n  %s %s\n\n", ui.MutedStyle.Render("📊 Total:"), ui.SuccessStyle.Render(fmt.Sprintf("%d item(s)", len(items))))
	return nil
}

func getStatusIcon(status models.ItemStatus) string {
	icons := map[models.ItemStatus]string{
		models.StatusBacklog:    "📚",
		models.StatusPlaying:    "🎮",
		models.StatusReading:    "📖",
		models.StatusWatching:   "📺",
		models.StatusInProgress: "🔄",
		models.StatusCompleted:  "✅",
		models.StatusAbandoned:  "❌",
	}
	if icon, ok := icons[status]; ok {
		return icon
	}
	return "❓"
}

func getStatusIconColored(status models.ItemStatus) string {
	switch status {
	case models.StatusBacklog:
		return ui.MutedStyle.Render("󰃰 ") // Nerd Font: backlog icon
	case models.StatusPlaying:
		return ui.StatusPlayingStyle.Render(" ") // Nerd Font: play icon
	case models.StatusWatching:
		return ui.StatusWatchingStyle.Render(" ") // Nerd Font: eye icon
	case models.StatusReading:
		return ui.StatusReadingStyle.Render(" ") // Nerd Font: book icon
	case models.StatusInProgress:
		return ui.InfoStyle.Render(" ") // Nerd Font: progress icon
	case models.StatusCompleted:
		return ui.StatusCompletedStyle.Render(" ") // Nerd Font: checkmark
	case models.StatusAbandoned:
		return ui.StatusAbandonedStyle.Render(" ") // Nerd Font: cross icon
	default:
		return ui.MutedStyle.Render("󰋗 ") // Nerd Font: question mark
	}
}

// Specific type commands

var listAnimeCmd = &cobra.Command{
	Use:   "anime",
	Short: "List all anime",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listByType(models.TypeAnime, "🎌 Your Anime", statusFilterFlag)
	},
}

var listBooksCmd = &cobra.Command{
	Use:   "books",
	Short: "List all books",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listByType(models.TypeBook, "📚 Your Books", statusFilterFlag)
	},
}

var listMoviesCmd = &cobra.Command{
	Use:   "movies",
	Short: "List all movies",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listByType(models.TypeMovie, "🎬 Your Movies", statusFilterFlag)
	},
}

var listSeriesCmd = &cobra.Command{
	Use:   "series",
	Short: "List all TV series",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listByType(models.TypeSeries, "📺 Your Series", statusFilterFlag)
	},
}

var listMangaCmd = &cobra.Command{
	Use:   "manga",
	Short: "List all manga",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listByType(models.TypeManga, "📖 Your Manga", statusFilterFlag)
	},
}

func listByType(itemType models.ItemType, title string, statusFilter string) error {
	store, err := storage.NewStore()
	if err != nil {
		return err
	}

	items, err := store.GetItemsByType(itemType)
	if err != nil {
		return err
	}

	// Sort by created_at (oldest first) to maintain consistent numbering within this type
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[i].CreatedAt.After(items[j].CreatedAt) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	// Filter by status if specified
	if statusFilter != "" {
		filtered := make([]models.ItemWithCategory, 0)
		for _, item := range items {
			if string(item.Status) == statusFilter {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if len(items) == 0 {
		fmt.Println(ui.BoxStyle.Render(
			ui.WarningStyle.Render("  No items found\n\n") +
				ui.MutedStyle.Render("  Add one with: ") +
				ui.InfoStyle.Render(fmt.Sprintf("ptrack add item <title> -c <category> -t %s", itemType)),
		))
		return nil
	}

	// Print header
	fmt.Println(ui.TitleStyle.Render(title))
	fmt.Println(ui.SeparatorHeavy("═", 100))
	fmt.Println()

	for idx, item := range items {
		statusIcon := getStatusIconColored(item.Status)
		itemNum := idx + 1

		// ID with color
		idStr := ui.IDStyle.Render(fmt.Sprintf("[%d]", itemNum))

		// Title with type color
		titleStyle := ui.GetTypeStyle(string(itemType))
		titleStr := titleStyle.Render(item.Title)

		// Category
		categoryStr := ui.MutedStyle.Render(fmt.Sprintf(" %s", item.CategoryName))

		// Show type-specific information
		switch itemType {
		case models.TypeAnime:
			studioInfo := ""
			if item.Studio != "" {
				studioInfo = ui.InfoStyle.Render(fmt.Sprintf(" %s", item.Studio))
			}
			episodeInfo := ""
			if item.Episodes > 0 {
				if item.CurrentEp > 0 {
					episodeInfo = ui.SuccessStyle.Render(fmt.Sprintf(" %d/%d eps", item.CurrentEp, item.Episodes))
				} else {
					episodeInfo = ui.MutedStyle.Render(fmt.Sprintf(" %d eps", item.Episodes))
				}
			}
			fmt.Printf("%s %s %s%s%s%s\n",
				idStr, statusIcon, titleStr, categoryStr, studioInfo, episodeInfo)

		case models.TypeBook:
			authorInfo := ""
			if item.Author != "" {
				authorInfo = ui.InfoStyle.Render(fmt.Sprintf(" %s", item.Author))
			}
			pageInfo := ""
			if item.Pages > 0 {
				if item.CurrentPage > 0 {
					pageInfo = ui.SuccessStyle.Render(fmt.Sprintf(" %d/%d pages", item.CurrentPage, item.Pages))
				} else {
					pageInfo = ui.MutedStyle.Render(fmt.Sprintf(" %d pages", item.Pages))
				}
			}
			fmt.Printf("%s %s %s%s%s%s\n",
				idStr, statusIcon, titleStr, categoryStr, authorInfo, pageInfo)

		case models.TypeSeries:
			episodeInfo := ""
			if item.Episodes > 0 {
				if item.CurrentEp > 0 {
					episodeInfo = ui.SuccessStyle.Render(fmt.Sprintf(" %d/%d eps", item.CurrentEp, item.Episodes))
				} else {
					episodeInfo = ui.MutedStyle.Render(fmt.Sprintf(" %d eps", item.Episodes))
				}
			}
			fmt.Printf("%s %s %s%s%s\n",
				idStr, statusIcon, titleStr, categoryStr, episodeInfo)

		case models.TypeManga:
			volumeInfo := ""
			if item.Volumes > 0 {
				if item.CurrentVol > 0 {
					volumeInfo = ui.SuccessStyle.Render(fmt.Sprintf(" Vol %d/%d", item.CurrentVol, item.Volumes))
				} else {
					volumeInfo = ui.MutedStyle.Render(fmt.Sprintf(" %d vols", item.Volumes))
				}
			}
			fmt.Printf("%s %s %s%s%s\n",
				idStr, statusIcon, titleStr, categoryStr, volumeInfo)

		case models.TypeGame:
			platformInfo := ""
			if item.Platform != "" {
				platformInfo = ui.InfoStyle.Render(fmt.Sprintf(" %s", item.Platform))
			}
			fmt.Printf("%s %s %s%s%s\n",
				idStr, statusIcon, titleStr, categoryStr, platformInfo)

		case models.TypeMovie:
			durationInfo := ""
			if item.Duration > 0 {
				durationInfo = ui.InfoStyle.Render(fmt.Sprintf(" %d min", item.Duration))
			}
			fmt.Printf("%s %s %s%s%s\n",
				idStr, statusIcon, titleStr, categoryStr, durationInfo)

		default:
			fmt.Printf("%s %s %s%s\n",
				idStr, statusIcon, titleStr, categoryStr)
		}
	}

	fmt.Println()
	fmt.Println(ui.SeparatorHeavy("═", 100))
	fmt.Println(ui.SuccessStyle.Render(fmt.Sprintf("  Total: %d %s", len(items), itemType)))
	fmt.Println()
	return nil
}

func init() {
	// Legacy commands
	listCmd.AddCommand(listConsolesCmd)
	listCmd.AddCommand(listGamesCmd)

	// New generic commands
	listCmd.AddCommand(listCategoriesCmd)
	listCmd.AddCommand(listItemsCmd)

	// Type-specific commands
	listCmd.AddCommand(listAnimeCmd)
	listCmd.AddCommand(listBooksCmd)
	listCmd.AddCommand(listMoviesCmd)
	listCmd.AddCommand(listSeriesCmd)
	listCmd.AddCommand(listMangaCmd)

	// Main list flags
	listCmd.Flags().BoolVar(&showAllFlag, "all", false, "Show all items grouped by type")

	// Legacy flags
	listGamesCmd.Flags().StringVarP(&consoleFilterFlag, "console", "c", "", "Filter by console")
	listGamesCmd.Flags().StringVarP(&statusFilterFlag, "status", "s", "", "Filter by status (backlog, playing, completed, abandoned)")

	// New command flags
	listCategoriesCmd.Flags().StringVarP(&typeFilterFlag, "type", "t", "", "Filter by type (gaming, anime, reading, watching, manga)")

	listItemsCmd.Flags().StringVarP(&typeFilterFlag, "type", "t", "", "Filter by type (game, anime, book, movie, series, manga)")
	listItemsCmd.Flags().StringVarP(&categoryFilterFlag, "category", "c", "", "Filter by category")
	listItemsCmd.Flags().StringVarP(&statusFilterFlag, "status", "s", "", "Filter by status")

	// Type-specific command flags (status filter)
	listAnimeCmd.Flags().StringVarP(&statusFilterFlag, "status", "s", "", "Filter by status (backlog, watching, completed, abandoned)")
	listBooksCmd.Flags().StringVarP(&statusFilterFlag, "status", "s", "", "Filter by status (backlog, reading, completed, abandoned)")
	listMoviesCmd.Flags().StringVarP(&statusFilterFlag, "status", "s", "", "Filter by status (backlog, watching, completed, abandoned)")
	listSeriesCmd.Flags().StringVarP(&statusFilterFlag, "status", "s", "", "Filter by status (backlog, watching, completed, abandoned)")
	listMangaCmd.Flags().StringVarP(&statusFilterFlag, "status", "s", "", "Filter by status (backlog, reading, completed, abandoned)")
}
