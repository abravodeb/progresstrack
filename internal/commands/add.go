package commands

import (
	"fmt"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/abravon/progresstrack/internal/storage"
	"github.com/abravon/progresstrack/internal/ui"
	"github.com/spf13/cobra"
)

var (
	consoleFlag string
	messageFlag string
	detailsFlag string
	idFlag      string

	// Flags for new generic commands
	categoryFlag string
	typeFlag     string

	// Flags for type-specific fields
	// Books
	authorFlag      string
	pagesFlag       int
	currentPageFlag int
	isbnFlag        string

	// Games
	platformFlag    string
	releaseYearFlag int

	// Movies/Series/Anime
	directorFlag  string
	durationFlag  int
	episodesFlag  int
	currentEpFlag int

	// Manga
	volumesFlag    int
	currentVolFlag int
	chaptersFlag   int

	// Anime
	studioFlag string
	seasonFlag int
	yearFlag   int
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add categories, items, or progress entries",
	Long: `Add new categories, items, or progress entries to your collection.

Categories organize your content (consoles, streaming platforms, genres, etc.)
Items are the content you're tracking (games, anime, books, movies, series, manga)
Progress entries record your advances like git commits.

Available commands:
  category - Add a category (gaming, anime, reading, watching, manga)
  item     - Add an item (game, anime, book, movie, series, manga)
  progress - Add a progress entry

Legacy commands (still supported):
  console  - Add a console (creates gaming category)
  game     - Add a game (creates game item)`,
}

var addConsoleCmd = &cobra.Command{
	Use:     "console [name]",
	Aliases: []string{"c", "platform"},
	Short:   "Add a new console",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		console, err := store.AddConsole(args[0])
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✨ Console added successfully!"))
		fmt.Println()
		fmt.Printf("  %s %s\n", ui.InfoStyle.Render("📱 Name:"), ui.BoldStyle.Render(console.Name))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🆔 ID:"), ui.IDStyle.Render(console.ID))
		fmt.Println()
		return nil
	},
}

var addGameCmd = &cobra.Command{
	Use:     "game [title]",
	Aliases: []string{"g"},
	Short:   "Add a new game",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if consoleFlag == "" {
			return fmt.Errorf("❌ --console flag is required")
		}

		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		game, err := store.AddGame(args[0], consoleFlag)
		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render(" Game added successfully!"))
		fmt.Println()
		titleStyle := ui.GetTypeStyle(string(models.TypeGame))
		fmt.Printf("  %s %s\n", ui.InfoStyle.Render(" Title:"), titleStyle.Render(game.Title))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🕹️  Console:"), ui.BoldStyle.Render(consoleFlag))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📌 Status:"), getStatusStyled(models.ItemStatus(game.Status)))
		fmt.Println()
		return nil
	},
}

var addProgressCmd = &cobra.Command{
	Use:     "progress [item]",
	Aliases: []string{"commit", "p", "log-progress"},
	Short:   "Add a progress entry for an item (use --id with --type, or provide title)",
	Long: `Add a progress entry to track your advances, like git commits.

You can identify the item by:
  - Title (provide as argument)
  - ID and type (use --id and --type flags)

Required flag:
  -m, --message   Progress message (required)

Optional flag:
  -d, --details   Additional details

Examples:
  # Add progress by item title
  ptrack add progress "Demon Slayer" -m "Episode 19: Hinokami Kagura" -d "Tanjiro's awakening scene was incredible!"
  ptrack add progress "Dare Devil" -m "Finished Season 1" -d "The hallway fight scene in episode 2 was amazing"
  ptrack add progress "Elden Ring" -m "Defeated Margit" -d "Took 15 tries but finally got him!"

  # Add progress by ID and type (useful when titles are duplicated)
  ptrack add progress --id 1 --type anime -m "Episode 20: Training Arc Begins"
  ptrack add progress --id 3 --type book -m "Chapter 15: The Plot Thickens" -d "Page 234"
  ptrack add progress --id 5 --type game -m "Reached level 50" -d "Unlocked new abilities"

  # Dry-run mode (preview without saving)
  ptrack add progress "Gachiakuta" -m "Episode 5: Epic fight" --dry-run`,
	Args: cobra.RangeArgs(0, 1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if messageFlag == "" {
			return fmt.Errorf("❌ --message flag is required")
		}

		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		var itemTitle string

		// Determine how to identify the item
		if idFlag != "" {
			// Look up item by ID (with optional type filter)
			item, err := store.GetItemByID(idFlag, models.ItemType(typeFlag))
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

		// Dry-run mode: show what would be done without executing
		if dryRunFlag {
			item, _ := store.GetItemByTitle(itemTitle)

			fmt.Println()
			fmt.Println(ui.WarningStyle.Render("🔍 DRY RUN MODE - No changes will be made"))
			fmt.Println(ui.Separator("─", 80))
			fmt.Println()

			if item != nil {
				titleStyle := ui.GetTypeStyle(string(item.Type))
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("Would add progress to:"), titleStyle.Render(itemTitle))
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("Type:"), titleStyle.Render(string(item.Type)))
			} else {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("Would add progress to:"), ui.BoldStyle.Render(itemTitle))
			}

			fmt.Printf("  %s %s\n", ui.InfoStyle.Render("💬 Message:"), ui.BoldStyle.Render(messageFlag))
			if detailsFlag != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📋 Details:"), detailsFlag)
			}
			fmt.Println()
			fmt.Println(ui.MutedStyle.Render("💡 Remove --dry-run to actually save this progress"))
			fmt.Println()
			return nil
		}

		progress, err := store.AddProgress(itemTitle, messageFlag, detailsFlag)
		if err != nil {
			return err
		}

		// Get item to display with proper styling
		item, _ := store.GetItemByTitle(itemTitle)

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("💾 Progress saved!"))
		fmt.Println(ui.Separator("─", 80))

		if item != nil {
			titleStyle := ui.GetTypeStyle(string(item.Type))
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Item:"), titleStyle.Render(itemTitle))
		} else {
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📝 Item:"), ui.BoldStyle.Render(itemTitle))
		}

		fmt.Printf("  %s %s\n", ui.InfoStyle.Render("💬 Message:"), ui.BoldStyle.Render(progress.Message))
		if progress.Details != "" {
			fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📋 Details:"), progress.Details)
		}
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🕒 Time:"), ui.InfoStyle.Render(progress.CreatedAt.Format("2006-01-02 15:04:05")))
		fmt.Println()
		return nil
	},
}

// NEW GENERIC COMMANDS

var addCategoryCmd = &cobra.Command{
	Use:     "category [name]",
	Aliases: []string{"cat"},
	Short:   "Add a new category (gaming, reading, watching, manga, anime)",
	Long: `Add a new category to organize your content.

Categories group items of similar types together.

Required flag:
  -t, --type   Category type: gaming, anime, reading, watching, manga

Examples:
  # Gaming categories
  ptrack add category "PlayStation 5" -t gaming
  ptrack add category "Nintendo Switch" -t gaming
  ptrack add category "PC Games" -t gaming

  # Anime categories
  ptrack add category "Crunchyroll" -t anime
  ptrack add category "Netflix Anime" -t anime

  # Reading categories (books)
  ptrack add category "Fantasy" -t reading
  ptrack add category "Sci-Fi" -t reading

  # Watching categories (movies/series)
  ptrack add category "Netflix" -t watching
  ptrack add category "Prime Video" -t watching
  ptrack add category "Action Movies" -t watching

  # Manga categories
  ptrack add category "Shonen Jump" -t manga
  ptrack add category "Seinen" -t manga`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if typeFlag == "" {
			return fmt.Errorf("❌ --type flag is required (gaming, reading, watching, manga, anime)")
		}

		// Validate type
		validTypes := []string{"gaming", "reading", "watching", "manga", "anime"}
		valid := false
		for _, t := range validTypes {
			if t == typeFlag {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("❌ invalid type. Valid options: %v", validTypes)
		}

		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		category, err := store.AddCategory(args[0], typeFlag)
		if err != nil {
			return err
		}

		emoji := map[string]string{
			"gaming":   " ",
			"reading":  " ",
			"watching": " ",
			"manga":    " ",
			"anime":    " ",
		}

		typeColor := map[string]string{
			"gaming":   "game",
			"reading":  "book",
			"watching": "movie",
			"manga":    "manga",
			"anime":    "anime",
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✨ Category added successfully!"))
		fmt.Println()
		nameStyle := ui.GetTypeStyle(typeColor[typeFlag])
		fmt.Printf("  %s %s\n", emoji[typeFlag], nameStyle.Render(category.Name))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📂 Type:"), ui.InfoStyle.Render(category.Type))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🆔 ID:"), ui.IDStyle.Render(category.ID))
		fmt.Println()
		return nil
	},
}

var addItemCmd = &cobra.Command{
	Use:     "item [title]",
	Aliases: []string{"i"},
	Short:   "Add a new item (game, book, movie, series, manga, anime)",
	Long: `Add a new item to track across different content types.

Required flags:
  -c, --category   Category name (e.g., "Netflix", "PlayStation 5", "Crunchyroll")
  -t, --type       Item type: game, anime, book, movie, series, manga

Examples:
  # Add a game
  ptrack add item "Elden Ring" -c "PlayStation 5" -t game --platform "PS5" --release-year 2022

  # Add an anime
  ptrack add item "Demon Slayer" -c "Crunchyroll" -t anime --studio "ufotable" --episodes 26 --season 1 --year 2019

  # Add a book
  ptrack add item "The Way of Kings" -c "Fantasy" -t book --author "Brandon Sanderson" --pages 1007 --isbn "978-0765326355"

  # Add a movie
  ptrack add item "Dune" -c "Sci-Fi Movies" -t movie --director "Denis Villeneuve" --duration 155 --year 2021

  # Add a series
  ptrack add item "Dare Devil" -c "Netflix" -t series --director "Drew Goddard" --episodes 13 --season 1 --year 2015

  # Add a manga
  ptrack add item "Chainsaw Man" -c "Shonen Jump" -t manga --author "Tatsuki Fujimoto" --volumes 13 --chapters 97

Type-specific flags:
  Game:   --platform, --release-year
  Anime:  --studio, --episodes, --season, --year
  Book:   --author, --pages, --isbn
  Movie:  --director, --duration, --year
  Series: --director, --episodes, --season, --year
  Manga:  --author, --volumes, --chapters`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if categoryFlag == "" {
			return fmt.Errorf("❌ --category flag is required")
		}
		if typeFlag == "" {
			return fmt.Errorf("❌ --type flag is required (game, book, movie, series, manga, anime)")
		}

		// Validate type
		validTypes := []models.ItemType{
			models.TypeGame,
			models.TypeBook,
			models.TypeMovie,
			models.TypeSeries,
			models.TypeManga,
			models.TypeAnime,
		}
		valid := false
		for _, t := range validTypes {
			if string(t) == typeFlag {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("❌ invalid type. Valid options: game, book, movie, series, manga, anime")
		}

		store, err := storage.NewStore()
		if err != nil {
			return err
		}

		// Find category
		category, err := store.GetCategoryByName(categoryFlag)
		if err != nil {
			return fmt.Errorf("❌ category '%s' not found", categoryFlag)
		}

		// Create item with type-specific fields
		item := &models.Item{
			Title:      args[0],
			CategoryID: category.ID,
			Type:       models.ItemType(typeFlag),
			Status:     models.StatusBacklog, // Default status
		}

		// Set type-specific fields
		switch models.ItemType(typeFlag) {
		case models.TypeBook:
			item.Author = authorFlag
			item.Pages = pagesFlag
			item.CurrentPage = currentPageFlag
			item.ISBN = isbnFlag

		case models.TypeGame:
			item.Platform = platformFlag
			item.ReleaseYear = releaseYearFlag

		case models.TypeMovie:
			item.Director = directorFlag
			item.Duration = durationFlag

		case models.TypeSeries:
			item.Director = directorFlag
			item.Episodes = episodesFlag
			item.CurrentEp = currentEpFlag

		case models.TypeManga:
			item.Volumes = volumesFlag
			item.CurrentVol = currentVolFlag
			item.Chapters = chaptersFlag

		case models.TypeAnime:
			item.Studio = studioFlag
			item.Episodes = episodesFlag
			item.CurrentEp = currentEpFlag
			item.Season = seasonFlag
			item.Year = yearFlag
		}

		createdItem, err := store.AddItem(item)
		if err != nil {
			return err
		}

		emoji := map[models.ItemType]string{
			models.TypeGame:   " ",
			models.TypeBook:   " ",
			models.TypeMovie:  "󰿎 ",
			models.TypeSeries: "󰃽 ",
			models.TypeManga:  " ",
			models.TypeAnime:  " ",
		}

		fmt.Println()
		fmt.Println(ui.SuccessStyle.Render("✨ Item added successfully!"))
		fmt.Println(ui.Separator("─", 80))
		fmt.Println()

		titleStyle := ui.GetTypeStyle(string(createdItem.Type))
		fmt.Printf("  %s %s\n", emoji[createdItem.Type], titleStyle.Render(createdItem.Title))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📂 Category:"), ui.InfoStyle.Render(categoryFlag))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📊 Type:"), titleStyle.Render(string(createdItem.Type)))
		fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📌 Status:"), getStatusStyled(createdItem.Status))

		// Show type-specific fields
		switch createdItem.Type {
		case models.TypeBook:
			if createdItem.Author != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("✍️  Author:"), ui.BoldStyle.Render(createdItem.Author))
			}
			if createdItem.Pages > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📄 Pages:"), ui.InfoStyle.Render(fmt.Sprintf("%d", createdItem.Pages)))
			}

		case models.TypeAnime:
			if createdItem.Studio != "" {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("🎨 Studio:"), ui.BoldStyle.Render(createdItem.Studio))
			}
			if createdItem.Episodes > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("󰃽  Episodes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", createdItem.Episodes)))
			}
			if createdItem.Year > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("📅 Year:"), ui.InfoStyle.Render(fmt.Sprintf("%d", createdItem.Year)))
			}

		case models.TypeSeries:
			if createdItem.Episodes > 0 {
				fmt.Printf("  %s %s\n", ui.MutedStyle.Render("󰃽  Episodes:"), ui.InfoStyle.Render(fmt.Sprintf("%d", createdItem.Episodes)))
			}
		}

		fmt.Println()
		return nil
	},
}

func getStatusStyled(status models.ItemStatus) string {
	switch status {
	case models.StatusPlaying:
		return ui.StatusPlayingStyle.Render(" " + string(status))
	case models.StatusWatching:
		return ui.StatusWatchingStyle.Render(" " + string(status))
	case models.StatusReading:
		return ui.StatusReadingStyle.Render(" " + string(status))
	case models.StatusBacklog:
		return ui.StatusBacklogStyle.Render("󰃰 " + string(status))
	case models.StatusCompleted:
		return ui.StatusCompletedStyle.Render(" " + string(status))
	case models.StatusAbandoned:
		return ui.StatusAbandonedStyle.Render(" " + string(status))
	case models.StatusInProgress:
		return ui.InfoStyle.Render(" " + string(status))
	default:
		return ui.MutedStyle.Render(string(status))
	}
}

func init() {
	// Legacy commands (for backward compatibility)
	addCmd.AddCommand(addConsoleCmd)
	addCmd.AddCommand(addGameCmd)
	addCmd.AddCommand(addProgressCmd)

	// New generic commands
	addCmd.AddCommand(addCategoryCmd)
	addCmd.AddCommand(addItemCmd)

	// Legacy command flags
	addGameCmd.Flags().StringVarP(&consoleFlag, "console", "c", "", "Console name (required)")
	addProgressCmd.Flags().StringVarP(&messageFlag, "message", "m", "", "Progress message (required)")
	addProgressCmd.Flags().StringVarP(&detailsFlag, "details", "d", "", "Additional details (optional)")
	addProgressCmd.Flags().StringVarP(&idFlag, "id", "i", "", "Item ID (alternative to providing title as argument)")
	addProgressCmd.Flags().StringVarP(&typeFlag, "type", "t", "", "Item type when using --id: game, anime, book, movie, series, manga (optional, needed if ID is ambiguous)")

	// New category command flags
	addCategoryCmd.Flags().StringVarP(&typeFlag, "type", "t", "", "Category type: gaming, reading, watching, manga, anime (required)")

	// New item command flags
	addItemCmd.Flags().StringVarP(&categoryFlag, "category", "c", "", "Category name (required)")
	addItemCmd.Flags().StringVarP(&typeFlag, "type", "t", "", "Item type: game, book, movie, series, manga, anime (required)")

	// Type-specific flags for items
	// Books
	addItemCmd.Flags().StringVar(&authorFlag, "author", "", "Book author")
	addItemCmd.Flags().IntVar(&pagesFlag, "pages", 0, "Total pages")
	addItemCmd.Flags().IntVar(&currentPageFlag, "current-page", 0, "Current page")
	addItemCmd.Flags().StringVar(&isbnFlag, "isbn", "", "ISBN number")

	// Games
	addItemCmd.Flags().StringVar(&platformFlag, "platform", "", "Gaming platform")
	addItemCmd.Flags().IntVar(&releaseYearFlag, "release-year", 0, "Release year")

	// Movies/Series
	addItemCmd.Flags().StringVar(&directorFlag, "director", "", "Director name")
	addItemCmd.Flags().IntVar(&durationFlag, "duration", 0, "Duration in minutes")
	addItemCmd.Flags().IntVar(&episodesFlag, "episodes", 0, "Total episodes")
	addItemCmd.Flags().IntVar(&currentEpFlag, "current-ep", 0, "Current episode")

	// Manga
	addItemCmd.Flags().IntVar(&volumesFlag, "volumes", 0, "Total volumes")
	addItemCmd.Flags().IntVar(&currentVolFlag, "current-vol", 0, "Current volume")
	addItemCmd.Flags().IntVar(&chaptersFlag, "chapters", 0, "Total chapters")

	// Anime
	addItemCmd.Flags().StringVar(&studioFlag, "studio", "", "Animation studio")
	addItemCmd.Flags().IntVar(&seasonFlag, "season", 0, "Season number")
	addItemCmd.Flags().IntVar(&yearFlag, "year", 0, "Year of release")
}
