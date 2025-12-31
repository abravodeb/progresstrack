package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/google/uuid"
)

// DefaultDBPath can be overridden at build time with -ldflags
var DefaultDBPath string

// Store represents the data storage
type Store struct {
	dataDir string
}

// Data represents all the data stored
type Data struct {
	Categories []models.Category `json:"categories"`
	Items      []models.Item     `json:"items"`
	Progresses []models.Progress `json:"progresses"`
}

// NewStore creates a new store instance
func NewStore() (*Store, error) {
	var dataDir string

	// Priority order:
	// 1. Environment variable PROGRESSTRACK_DB (highest priority)
	// 2. DefaultDBPath (set via ldflags at compile time)
	// 3. Default home directory location (lowest priority)

	if envDir := os.Getenv("PROGRESSTRACK_DB"); envDir != "" {
		dataDir = envDir
	} else if DefaultDBPath != "" {
		dataDir = DefaultDBPath
	} else {
		// Fallback to default location
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}

		// Use .progresstrack directory (but check .gametrack for migration)
		dataDir = filepath.Join(homeDir, ".progresstrack")
		oldDataDir := filepath.Join(homeDir, ".gametrack")

		// Check if old directory exists and new doesn't
		if _, err := os.Stat(oldDataDir); err == nil {
			if _, err := os.Stat(dataDir); os.IsNotExist(err) {
				// Rename old directory to new
				if err := os.Rename(oldDataDir, dataDir); err != nil {
					// If rename fails, use old directory
					dataDir = oldDataDir
				}
			}
		}
	}

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	store := &Store{dataDir: dataDir}

	// Check and migrate if needed
	if err := store.CheckAndMigrate(); err != nil {
		fmt.Printf("⚠️  Migration warning: %v\n", err)
	}

	return store, nil
}

// Load loads all data from disk
func (s *Store) Load() (*Data, error) {
	dataFile := filepath.Join(s.dataDir, "data.json")

	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		return &Data{
			Categories: []models.Category{},
			Items:      []models.Item{},
			Progresses: []models.Progress{},
		}, nil
	}

	fileData, err := os.ReadFile(dataFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read data file: %w", err)
	}

	var data Data
	if err := json.Unmarshal(fileData, &data); err != nil {
		return nil, fmt.Errorf("failed to parse data file: %w", err)
	}

	// Initialize slices if nil
	if data.Categories == nil {
		data.Categories = []models.Category{}
	}
	if data.Items == nil {
		data.Items = []models.Item{}
	}
	if data.Progresses == nil {
		data.Progresses = []models.Progress{}
	}

	return &data, nil
}

// Save saves all data to disk
func (s *Store) Save(data *Data) error {
	dataFile := filepath.Join(s.dataDir, "data.json")

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	if err := os.WriteFile(dataFile, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write data file: %w", err)
	}

	return nil
}

// AddCategory adds a new category
func (s *Store) AddCategory(name, categoryType string) (*models.Category, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Check if category already exists
	for _, c := range data.Categories {
		if c.Name == name && c.Type == categoryType {
			return nil, fmt.Errorf("category '%s' of type '%s' already exists", name, categoryType)
		}
	}

	category := &models.Category{
		ID:        uuid.New().String(),
		Name:      name,
		Type:      categoryType,
		CreatedAt: time.Now(),
	}

	data.Categories = append(data.Categories, *category)
	if err := s.Save(data); err != nil {
		return nil, err
	}

	return category, nil
}

// GetCategories returns all categories
func (s *Store) GetCategories() ([]models.Category, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}
	return data.Categories, nil
}

// GetCategoriesByType returns categories filtered by type
func (s *Store) GetCategoriesByType(categoryType string) ([]models.Category, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	filtered := make([]models.Category, 0)
	for _, c := range data.Categories {
		if c.Type == categoryType {
			filtered = append(filtered, c)
		}
	}
	return filtered, nil
}

// GetCategoryByName returns a category by name
func (s *Store) GetCategoryByName(name string) (*models.Category, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	for _, c := range data.Categories {
		if c.Name == name {
			return &c, nil
		}
	}

	return nil, fmt.Errorf("category '%s' not found", name)
}

// DeleteCategory deletes a category if it has no items
func (s *Store) DeleteCategory(categoryName string) error {
	data, err := s.Load()
	if err != nil {
		return err
	}

	// Find category
	var categoryID string
	categoryIndex := -1
	for i, c := range data.Categories {
		if c.Name == categoryName {
			categoryID = c.ID
			categoryIndex = i
			break
		}
	}

	if categoryIndex == -1 {
		return fmt.Errorf("category '%s' not found", categoryName)
	}

	// Check if category has items
	itemCount := s.countItemsByCategory(data, categoryID)
	if itemCount > 0 {
		return fmt.Errorf("cannot delete category '%s': it has %d item(s) associated. Delete items first", categoryName, itemCount)
	}

	// Remove category
	data.Categories = append(data.Categories[:categoryIndex], data.Categories[categoryIndex+1:]...)

	return s.Save(data)
}

// countItemsByCategory counts items for a category
func (s *Store) countItemsByCategory(data *Data, categoryID string) int {
	count := 0
	for _, item := range data.Items {
		if item.CategoryID == categoryID {
			count++
		}
	}
	return count
}

// DeleteItem deletes an item by title
func (s *Store) DeleteItem(title string) error {
	data, err := s.Load()
	if err != nil {
		return err
	}

	// Find item
	var itemID string
	itemIndex := -1
	for i, item := range data.Items {
		if item.Title == title {
			itemID = item.ID
			itemIndex = i
			break
		}
	}

	if itemIndex == -1 {
		return fmt.Errorf("item '%s' not found", title)
	}

	// Delete all progress entries for this item
	newProgresses := make([]models.Progress, 0)
	for _, progress := range data.Progresses {
		if progress.ItemID != itemID {
			newProgresses = append(newProgresses, progress)
		}
	}
	data.Progresses = newProgresses

	// Remove item
	data.Items = append(data.Items[:itemIndex], data.Items[itemIndex+1:]...)

	return s.Save(data)
}

// DeleteItemByID deletes an item by ID and type
func (s *Store) DeleteItemByID(id string, itemType models.ItemType) error {
	data, err := s.Load()
	if err != nil {
		return err
	}

	// Find item by ID and type
	var itemID string
	itemIndex := -1

	// If type is specified, use GetItemByID logic
	if itemType != "" {
		item, err := s.GetItemByID(id, itemType)
		if err != nil {
			return err
		}
		itemID = item.ID

		// Find in array
		for i, dataItem := range data.Items {
			if dataItem.ID == itemID {
				itemIndex = i
				break
			}
		}
	} else {
		// Try to find by ID without type filter
		for i, item := range data.Items {
			if item.ID == id {
				itemID = item.ID
				itemIndex = i
				break
			}
		}
	}

	if itemIndex == -1 {
		if itemType != "" {
			return fmt.Errorf("item with ID '%s' and type '%s' not found", id, itemType)
		}
		return fmt.Errorf("item with ID '%s' not found", id)
	}

	// Delete all progress entries for this item
	newProgresses := make([]models.Progress, 0)
	for _, progress := range data.Progresses {
		if progress.ItemID != itemID {
			newProgresses = append(newProgresses, progress)
		}
	}
	data.Progresses = newProgresses

	// Remove item
	data.Items = append(data.Items[:itemIndex], data.Items[itemIndex+1:]...)

	return s.Save(data)
}

// DeleteProgress deletes a specific progress entry by its ID
func (s *Store) DeleteProgress(progressID string) error {
	data, err := s.Load()
	if err != nil {
		return err
	}

	// Find progress
	progressIndex := -1
	for i, progress := range data.Progresses {
		if progress.ID == progressID {
			progressIndex = i
			break
		}
	}

	if progressIndex == -1 {
		return fmt.Errorf("progress entry with ID '%s' not found", progressID)
	}

	// Remove progress
	data.Progresses = append(data.Progresses[:progressIndex], data.Progresses[progressIndex+1:]...)

	return s.Save(data)
}

// AddItem adds a new item
func (s *Store) AddItem(item *models.Item) (*models.Item, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Verify category exists
	categoryExists := false
	for _, c := range data.Categories {
		if c.ID == item.CategoryID {
			categoryExists = true
			break
		}
	}
	if !categoryExists {
		return nil, fmt.Errorf("category with ID '%s' not found", item.CategoryID)
	}

	// Set defaults
	item.ID = uuid.New().String()
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()

	if item.Status == "" {
		item.Status = models.StatusBacklog
	}

	data.Items = append(data.Items, *item)
	if err := s.Save(data); err != nil {
		return nil, err
	}

	return item, nil
}

// GetItems returns all items with category information
func (s *Store) GetItems() ([]models.ItemWithCategory, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Create category map for quick lookup
	categoryMap := make(map[string]string)
	for _, c := range data.Categories {
		categoryMap[c.ID] = c.Name
	}

	items := make([]models.ItemWithCategory, 0, len(data.Items))
	for _, item := range data.Items {
		items = append(items, models.ItemWithCategory{
			Item:         item,
			CategoryName: categoryMap[item.CategoryID],
		})
	}

	return items, nil
}

// GetItemsByType returns items filtered by type
func (s *Store) GetItemsByType(itemType models.ItemType) ([]models.ItemWithCategory, error) {
	allItems, err := s.GetItems()
	if err != nil {
		return nil, err
	}

	filtered := make([]models.ItemWithCategory, 0)
	for _, item := range allItems {
		if item.Type == itemType {
			filtered = append(filtered, item)
		}
	}

	return filtered, nil
}

// GetItemsByCategory returns items filtered by category
func (s *Store) GetItemsByCategory(categoryName string) ([]models.ItemWithCategory, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Find category ID
	var categoryID string
	for _, c := range data.Categories {
		if c.Name == categoryName {
			categoryID = c.ID
			break
		}
	}

	if categoryID == "" {
		return nil, fmt.Errorf("category '%s' not found", categoryName)
	}

	items := make([]models.ItemWithCategory, 0)
	for _, item := range data.Items {
		if item.CategoryID == categoryID {
			items = append(items, models.ItemWithCategory{
				Item:         item,
				CategoryName: categoryName,
			})
		}
	}

	return items, nil
}

// GetItemByTitle returns an item by title
func (s *Store) GetItemByTitle(title string) (*models.Item, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	for _, item := range data.Items {
		if item.Title == title {
			return &item, nil
		}
	}

	return nil, fmt.Errorf("item '%s' not found", title)
}

// GetItemByID returns an item by its ID or index number (supports numerical IDs like "1", "2", etc.)
// When using numbers, it searches within each type independently (anime #1, book #1, etc.)
// If itemType is specified, it only searches within that type
func (s *Store) GetItemByID(id string, itemType models.ItemType) (*models.Item, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Check if ID is a number (like "1", "2", etc.)
	var itemIndex int
	_, err = fmt.Sscanf(id, "%d", &itemIndex)
	if err == nil && itemIndex > 0 {
		// Group items by type
		itemsByType := make(map[models.ItemType][]models.Item)
		for _, item := range data.Items {
			itemsByType[item.Type] = append(itemsByType[item.Type], item)
		}

		// Sort each type by created_at (oldest first)
		for iType := range itemsByType {
			items := itemsByType[iType]
			for i := 0; i < len(items)-1; i++ {
				for j := i + 1; j < len(items); j++ {
					if items[i].CreatedAt.After(items[j].CreatedAt) {
						items[i], items[j] = items[j], items[i]
					}
				}
			}
			itemsByType[iType] = items
		}

		// If type is specified, only search in that type
		if itemType != "" {
			items := itemsByType[itemType]
			if itemIndex <= len(items) {
				return &items[itemIndex-1], nil
			}
			return nil, fmt.Errorf("item #%d not found in %s (you have %d %s)", itemIndex, itemType, len(items), itemType)
		}

		// Find items with this number across all types
		var foundItems []models.Item
		var foundTypes []models.ItemType
		for iType, items := range itemsByType {
			if itemIndex <= len(items) {
				foundItems = append(foundItems, items[itemIndex-1])
				foundTypes = append(foundTypes, iType)
			}
		}

		if len(foundItems) == 0 {
			return nil, fmt.Errorf("item number %d not found in any category", itemIndex)
		} else if len(foundItems) == 1 {
			return &foundItems[0], nil
		} else {
			// Multiple items with same number in different types
			typeNames := make([]string, len(foundTypes))
			for i, t := range foundTypes {
				typeNames[i] = string(t)
			}
			return nil, fmt.Errorf("ambiguous: item #%d exists in multiple types (%v). Use --type flag to specify (e.g., --type anime)", itemIndex, typeNames)
		}
	}

	// First try exact UUID match
	for _, item := range data.Items {
		if item.ID == id {
			return &item, nil
		}
	}

	// If no exact match, try prefix match (for shortened UUIDs like "abc12345")
	var matches []models.Item
	for _, item := range data.Items {
		if len(item.ID) >= len(id) && item.ID[:len(id)] == id {
			matches = append(matches, item)
		}
	}

	if len(matches) == 1 {
		return &matches[0], nil
	} else if len(matches) > 1 {
		return nil, fmt.Errorf("ambiguous ID '%s': matches multiple items", id)
	}

	return nil, fmt.Errorf("item with ID '%s' not found", id)
}

// UpdateItemStatus updates the status of an item
func (s *Store) UpdateItemStatus(title string, status models.ItemStatus) error {
	data, err := s.Load()
	if err != nil {
		return err
	}

	found := false
	for i, item := range data.Items {
		if item.Title == title {
			data.Items[i].Status = status
			data.Items[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("item '%s' not found", title)
	}

	return s.Save(data)
}

// UpdateItem updates an existing item with new values
// Preserves immutable fields (ID, CreatedAt) and auto-updates UpdatedAt
func (s *Store) UpdateItem(item *models.Item) error {
	data, err := s.Load()
	if err != nil {
		return err
	}

	// Find item by ID
	itemIndex := -1
	for i, existingItem := range data.Items {
		if existingItem.ID == item.ID {
			itemIndex = i
			break
		}
	}

	if itemIndex == -1 {
		return fmt.Errorf("item with ID '%s' not found", item.ID)
	}

	// Preserve immutable fields
	item.ID = data.Items[itemIndex].ID
	item.CreatedAt = data.Items[itemIndex].CreatedAt
	item.UpdatedAt = time.Now()

	// Update the item
	data.Items[itemIndex] = *item

	return s.Save(data)
}

// AddProgress adds a progress entry
func (s *Store) AddProgress(itemTitle, message, details string) (*models.Progress, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Find item
	var itemID string
	for _, item := range data.Items {
		if item.Title == itemTitle {
			itemID = item.ID
			break
		}
	}

	if itemID == "" {
		return nil, fmt.Errorf("item '%s' not found", itemTitle)
	}

	progress := &models.Progress{
		ID:        uuid.New().String(),
		ItemID:    itemID,
		Message:   message,
		Details:   details,
		CreatedAt: time.Now(),
	}

	data.Progresses = append(data.Progresses, *progress)
	if err := s.Save(data); err != nil {
		return nil, err
	}

	return progress, nil
}

// GetProgressByItem returns all progress entries for an item
func (s *Store) GetProgressByItem(itemTitle string) ([]models.Progress, error) {
	data, err := s.Load()
	if err != nil {
		return nil, err
	}

	// Find item
	var itemID string
	for _, item := range data.Items {
		if item.Title == itemTitle {
			itemID = item.ID
			break
		}
	}

	if itemID == "" {
		return nil, fmt.Errorf("item '%s' not found", itemTitle)
	}

	progresses := make([]models.Progress, 0)
	for _, p := range data.Progresses {
		if p.ItemID == itemID {
			progresses = append(progresses, p)
		}
	}

	return progresses, nil
}

// ============================================================================
// BACKWARD COMPATIBILITY METHODS
// These methods provide compatibility with old GameTrack API
// They translate old calls (Console/Game) to new calls (Category/Item)
// ============================================================================

// AddConsole adds a new console (backward compatible - creates a gaming category)
func (s *Store) AddConsole(name string) (*models.Console, error) {
	category, err := s.AddCategory(name, "gaming")
	if err != nil {
		return nil, err
	}

	// Convert Category to Console
	console := &models.Console{
		ID:        category.ID,
		Name:      category.Name,
		CreatedAt: category.CreatedAt,
	}

	return console, nil
}

// GetConsoles returns all consoles (backward compatible - returns gaming categories)
func (s *Store) GetConsoles() ([]models.Console, error) {
	categories, err := s.GetCategoriesByType("gaming")
	if err != nil {
		return nil, err
	}

	// Convert to Console slice
	consoles := make([]models.Console, 0, len(categories))
	for _, c := range categories {
		consoles = append(consoles, models.Console{
			ID:        c.ID,
			Name:      c.Name,
			CreatedAt: c.CreatedAt,
		})
	}

	return consoles, nil
}

// AddGame adds a new game (backward compatible - creates a game item)
func (s *Store) AddGame(title, consoleName string) (*models.Game, error) {
	// Find category (console)
	category, err := s.GetCategoryByName(consoleName)
	if err != nil {
		return nil, fmt.Errorf("console '%s' not found", consoleName)
	}

	// Create item
	item := &models.Item{
		Title:      title,
		CategoryID: category.ID,
		Type:       models.TypeGame,
		Status:     models.StatusBacklog,
	}

	createdItem, err := s.AddItem(item)
	if err != nil {
		return nil, err
	}

	// Convert Item to Game
	game := &models.Game{
		ID:          createdItem.ID,
		Title:       createdItem.Title,
		ConsoleID:   createdItem.CategoryID,
		Status:      string(createdItem.Status),
		CreatedAt:   createdItem.CreatedAt,
		UpdatedAt:   createdItem.UpdatedAt,
		ReleaseYear: createdItem.ReleaseYear,
	}

	return game, nil
}

// GetGames returns all games (backward compatible - returns game items)
func (s *Store) GetGames() ([]models.GameWithConsole, error) {
	items, err := s.GetItemsByType(models.TypeGame)
	if err != nil {
		return nil, err
	}

	// Convert to GameWithConsole slice
	games := make([]models.GameWithConsole, 0, len(items))
	for _, item := range items {
		games = append(games, models.GameWithConsole{
			Game: models.Game{
				ID:          item.ID,
				Title:       item.Title,
				ConsoleID:   item.CategoryID,
				Status:      string(item.Status),
				CreatedAt:   item.CreatedAt,
				UpdatedAt:   item.UpdatedAt,
				ReleaseYear: item.ReleaseYear,
			},
			ConsoleName: item.CategoryName,
		})
	}

	return games, nil
}

// GetGamesByConsole returns games filtered by console (backward compatible)
func (s *Store) GetGamesByConsole(consoleName string) ([]models.GameWithConsole, error) {
	items, err := s.GetItemsByCategory(consoleName)
	if err != nil {
		return nil, err
	}

	// Filter only games and convert
	games := make([]models.GameWithConsole, 0)
	for _, item := range items {
		if item.Type == models.TypeGame {
			games = append(games, models.GameWithConsole{
				Game: models.Game{
					ID:          item.ID,
					Title:       item.Title,
					ConsoleID:   item.CategoryID,
					Status:      string(item.Status),
					CreatedAt:   item.CreatedAt,
					UpdatedAt:   item.UpdatedAt,
					ReleaseYear: item.ReleaseYear,
				},
				ConsoleName: item.CategoryName,
			})
		}
	}

	return games, nil
}

// GetGameByTitle returns a game by title (backward compatible)
func (s *Store) GetGameByTitle(title string) (*models.Game, error) {
	item, err := s.GetItemByTitle(title)
	if err != nil {
		return nil, err
	}

	// Convert Item to Game
	game := &models.Game{
		ID:          item.ID,
		Title:       item.Title,
		ConsoleID:   item.CategoryID,
		Status:      string(item.Status),
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		ReleaseYear: item.ReleaseYear,
	}

	return game, nil
}

// UpdateGameStatus updates a game's status (backward compatible)
func (s *Store) UpdateGameStatus(title string, status string) error {
	return s.UpdateItemStatus(title, models.ItemStatus(status))
}

// GetProgressByGame returns progress for a game (backward compatible)
func (s *Store) GetProgressByGame(gameTitle string) ([]models.Progress, error) {
	return s.GetProgressByItem(gameTitle)
}

// DeleteConsole deletes a console (backward compatible)
func (s *Store) DeleteConsole(consoleName string) error {
	return s.DeleteCategory(consoleName)
}
