package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/abravon/progresstrack/internal/models"
	"github.com/abravon/progresstrack/internal/storage"
	"github.com/abravon/progresstrack/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

// Screen types
type screen int

const (
	dashboardScreen screen = iota
	typeListScreen
	itemDetailScreen
	categoriesScreen
	categoryDetailScreen
	addProgressScreen
	changeStatusScreen
	deleteConfirmScreen
	editItemScreen
	addItemScreen
	addCategoryScreen
	globalSearchScreen
)

// Model represents the UI state
type model struct {
	screen       screen
	cursor       int
	store        *storage.Store
	width        int
	height       int

	// Current view context
	currentType    models.ItemType
	statusFilter   models.ItemStatus
	previousScreen screen // for back navigation

	// Data
	items      []models.ItemWithCategory
	categories []models.Category
	progresses []models.Progress
	stats      map[models.ItemType]typeStats

	// Selected items
	selectedItem *models.ItemWithCategory
	selectedCat  *models.Category

	// Input mode (for adding progress)
	inputMode    bool
	inputField   string // "message" or "details"
	messageInput string
	detailsInput string

	// Status selection
	statusOptions []models.ItemStatus
	statusCursor  int

	// Edit mode fields
	editInputs     map[string]string // field name → current value
	editFieldsList []string          // ordered list of editable fields for cursor navigation

	// Add item mode fields
	newItemStep        int               // 0=select type, 1=fill form
	newItemType        models.ItemType   // selected type for new item
	newItemInputs      map[string]string // field name → value
	newItemFieldsList  []string          // ordered list of fields for cursor navigation
	newItemCategories  []models.Category // categories for selected type

	// Add category mode fields
	newCategoryStep   int               // 0=select type, 1=fill form
	newCategoryType   string            // selected type for new category (gaming, anime, reading, watching, manga)
	newCategoryName   string            // category name input

	// Search mode fields
	searchMode        bool                       // whether search is active
	searchQuery       string                     // current search query
	filteredItems     []models.ItemWithCategory  // filtered items for local search
	allItems          []models.ItemWithCategory  // all items for global search

	// UI state
	message     string
	showMessage bool
	err         error
}

// typeStats holds statistics for a content type
type typeStats struct {
	total      int
	inProgress int // playing/watching/reading
}

// Initialize the model
func initialModel() model {
	store, err := storage.NewStore()
	if err != nil {
		return model{err: err}
	}

	m := model{
		screen: dashboardScreen,
		cursor: 0,
		store:  store,
		stats:  make(map[models.ItemType]typeStats),
	}

	// Load initial stats
	m.loadStats()

	return m
}

func (m *model) loadStats() {
	items, err := m.store.GetItems()
	if err != nil {
		m.err = err
		return
	}

	// Reset stats
	m.stats = make(map[models.ItemType]typeStats)

	// Count items by type
	for _, item := range items {
		stats := m.stats[item.Type]
		stats.total++

		// Count in-progress items
		if item.Status == models.StatusPlaying ||
			item.Status == models.StatusWatching ||
			item.Status == models.StatusReading ||
			item.Status == models.StatusInProgress {
			stats.inProgress++
		}

		m.stats[item.Type] = stats
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

// Update handles all input
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Search mode (for filtering)
		if m.searchMode {
			return m.handleSearchMode(msg)
		}

		// Input mode (for text entry)
		if m.inputMode {
			return m.handleInputMode(msg)
		}

		// Normal navigation mode
		return m.handleNavigation(msg)
	}

	return m, nil
}

// Handle input mode (text entry)
func (m model) handleInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Edit screen handling
	if m.screen == editItemScreen {
		return m.handleEditInputMode(msg)
	}

	// Add item screen handling
	if m.screen == addItemScreen {
		return m.handleAddItemInputMode(msg)
	}

	// Add category screen handling
	if m.screen == addCategoryScreen {
		return m.handleAddCategoryInputMode(msg)
	}

	// Add progress screen handling
	switch msg.String() {
	case "esc":
		m.inputMode = false
		return m, nil

	case "tab":
		// Switch between message and details
		if m.inputField == "message" {
			m.inputField = "details"
		} else {
			m.inputField = "message"
		}

	case "enter":
		// Save progress if we have a message
		if m.messageInput != "" && m.selectedItem != nil {
			_, err := m.store.AddProgress(m.selectedItem.Title, m.messageInput, m.detailsInput)
			if err != nil {
				m.showMessage = true
				m.message = fmt.Sprintf("❌ Error: %v", err)
			} else {
				m.showMessage = true
				m.message = "✅ Progress added successfully!"

				// Reload progress
				progresses, _ := m.store.GetProgressByItem(m.selectedItem.Title)
				m.progresses = progresses

				// Clear inputs
				m.messageInput = ""
				m.detailsInput = ""
			}
			m.inputMode = false
			m.screen = itemDetailScreen
		}

	case "backspace":
		if m.inputField == "message" && len(m.messageInput) > 0 {
			m.messageInput = m.messageInput[:len(m.messageInput)-1]
		} else if m.inputField == "details" && len(m.detailsInput) > 0 {
			m.detailsInput = m.detailsInput[:len(m.detailsInput)-1]
		}

	default:
		// Add character to current field
		if len(msg.String()) == 1 {
			if m.inputField == "message" {
				m.messageInput += msg.String()
			} else {
				m.detailsInput += msg.String()
			}
		}
	}

	return m, nil
}

// Handle edit input mode (for editing item fields)
func (m model) handleEditInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.inputMode = false
		return m, nil

	case "enter":
		m.inputMode = false
		return m, nil

	case "backspace":
		// Edit current field
		if m.cursor < len(m.editFieldsList) {
			field := m.editFieldsList[m.cursor]
			if val := m.editInputs[field]; len(val) > 0 {
				m.editInputs[field] = val[:len(val)-1]
			}
		}

	default:
		// Add character to current field
		if len(msg.String()) == 1 && m.cursor < len(m.editFieldsList) {
			field := m.editFieldsList[m.cursor]
			m.editInputs[field] += msg.String()
		}
	}

	return m, nil
}

// Handle search mode (for filtering items)
func (m model) handleSearchMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Exit search mode
		m.searchMode = false
		m.searchQuery = ""
		m.cursor = 0
		// Restore original items for local search
		if m.screen == typeListScreen || m.screen == categoryDetailScreen {
			m.filteredItems = nil
		}
		// For global search, go back to dashboard
		if m.screen == globalSearchScreen {
			m.screen = m.previousScreen
			m.filteredItems = nil
			m.allItems = nil
		}
		return m, nil

	case "enter":
		// Select item from filtered results
		if m.screen == globalSearchScreen && len(m.filteredItems) > 0 && m.cursor < len(m.filteredItems) {
			m.selectedItem = &m.filteredItems[m.cursor]
			// Load progress
			progresses, _ := m.store.GetProgressByItem(m.selectedItem.Title)
			m.progresses = progresses
			m.screen = itemDetailScreen
			m.searchMode = false
			m.cursor = 0
		} else if (m.screen == typeListScreen || m.screen == categoryDetailScreen) && len(m.filteredItems) > 0 && m.cursor < len(m.filteredItems) {
			m.selectedItem = &m.filteredItems[m.cursor]
			// Load progress
			progresses, _ := m.store.GetProgressByItem(m.selectedItem.Title)
			m.progresses = progresses
			m.screen = itemDetailScreen
			m.searchMode = false
			m.cursor = 0
		}
		return m, nil

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case "down", "j":
		maxCursor := len(m.filteredItems) - 1
		if m.cursor < maxCursor {
			m.cursor++
		}
		return m, nil

	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.filterItems()
			m.cursor = 0
		}
		return m, nil

	default:
		// Add character to search query
		if len(msg.String()) == 1 {
			m.searchQuery += msg.String()
			m.filterItems()
			m.cursor = 0
		}
	}

	return m, nil
}

// Filter items based on search query
func (m *model) filterItems() {
	query := strings.ToLower(m.searchQuery)

	if query == "" {
		// Show all items if query is empty
		if m.screen == globalSearchScreen {
			m.filteredItems = m.allItems
		} else {
			m.filteredItems = m.items
		}
		return
	}

	// Filter items
	var filtered []models.ItemWithCategory
	sourceItems := m.items
	if m.screen == globalSearchScreen {
		sourceItems = m.allItems
	}

	for _, item := range sourceItems {
		// Search in title, category name, and type
		if strings.Contains(strings.ToLower(item.Title), query) ||
			strings.Contains(strings.ToLower(item.CategoryName), query) ||
			strings.Contains(strings.ToLower(string(item.Type)), query) {
			filtered = append(filtered, item)
		}
	}

	m.filteredItems = filtered
}

// Handle normal navigation
func (m model) handleNavigation(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "ctrl+s":
		// Save edits (only in editItemScreen)
		if m.screen == editItemScreen {
			err := m.saveItemEdits()
			if err != nil {
				m.showMessage = true
				m.message = ui.DangerStyle.Render(fmt.Sprintf("❌ Error: %v", err))
			} else {
				m.showMessage = true
				m.message = ui.SuccessStyle.Render("✅ Item updated successfully!")
				// Reload items to show changes
				m.items, _ = m.store.GetItemsByType(m.selectedItem.Type)
			}
		}
		// Save new item (only in addItemScreen step 1)
		if m.screen == addItemScreen && m.newItemStep == 1 {
			err := m.saveNewItem()
			if err != nil {
				m.showMessage = true
				m.message = ui.DangerStyle.Render(fmt.Sprintf("❌ Error: %v", err))
			} else {
				m.showMessage = true
				m.message = ui.SuccessStyle.Render("✅ Item created successfully!")
				// Go back to previous screen
				m.screen = m.previousScreen
				// Reload stats and items
				m.loadStats()
				if m.previousScreen == typeListScreen {
					m.loadItemsByType()
				}
			}
		}
		// Save new category (only in addCategoryScreen step 1)
		if m.screen == addCategoryScreen && m.newCategoryStep == 1 {
			err := m.saveNewCategory()
			if err != nil {
				m.showMessage = true
				m.message = ui.DangerStyle.Render(fmt.Sprintf("❌ Error: %v", err))
			} else {
				m.showMessage = true
				m.message = ui.SuccessStyle.Render("✅ Category created successfully!")
				// Go back to previous screen
				m.screen = m.previousScreen
				// Reload categories
				m.loadCategories()
			}
		}
		return m, nil

	case "q":
		if m.screen == dashboardScreen {
			return m, tea.Quit
		}
		// Go back to dashboard
		m.screen = dashboardScreen
		m.cursor = 0
		m.showMessage = false
		return m, nil

	case "esc":
		return m.handleBack()

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		m.cursor = m.handleDown()

	case "enter":
		return m.handleEnter()

	// Quick access keys (dashboard)
	case "1", "2", "3", "4", "5", "6", "7", "8":
		if m.screen == dashboardScreen {
			return m.handleQuickAccess(msg.String())
		}

	// Action keys (type list screen)
	case "a":
		if m.screen == typeListScreen && len(m.items) > 0 && m.cursor < len(m.items) {
			m.selectedItem = &m.items[m.cursor]
			m.screen = addProgressScreen
			m.inputMode = true
			m.inputField = "message"
			m.messageInput = ""
			m.detailsInput = ""
			m.cursor = 0
		}

	case "s":
		if m.screen == typeListScreen && len(m.items) > 0 && m.cursor < len(m.items) {
			m.selectedItem = &m.items[m.cursor]
			m.screen = changeStatusScreen
			m.statusCursor = 0
			m.loadStatusOptions()
			m.cursor = 0
		}

	case "d":
		if m.screen == typeListScreen && len(m.items) > 0 && m.cursor < len(m.items) {
			m.selectedItem = &m.items[m.cursor]
			m.screen = deleteConfirmScreen
			m.cursor = 0
		}

	case "e":
		// Edit from typeListScreen or itemDetailScreen
		if (m.screen == typeListScreen || m.screen == itemDetailScreen) && m.selectedItem != nil {
			m.previousScreen = m.screen
			m.screen = editItemScreen
			m.cursor = 0
			m.inputMode = false
			m.initEditMode()
		}

	case "n":
		// New item - from dashboard, typeListScreen, categoriesScreen, or categoryDetailScreen
		if m.screen == dashboardScreen || m.screen == typeListScreen || m.screen == categoriesScreen || m.screen == categoryDetailScreen {
			m.previousScreen = m.screen
			m.screen = addItemScreen
			m.cursor = 0
			m.inputMode = false
			m.newItemStep = 0 // Start at type selection
			m.initAddItemMode()
		}

	case "c":
		// Create category - from dashboard or categoriesScreen
		if m.screen == dashboardScreen || m.screen == categoriesScreen {
			m.previousScreen = m.screen
			m.screen = addCategoryScreen
			m.cursor = 0
			m.inputMode = false
			m.newCategoryStep = 0 // Start at type selection
			m.initAddCategoryMode()
		}

	case "/":
		// Search - local search in typeListScreen or categoryDetailScreen
		if m.screen == typeListScreen || m.screen == categoryDetailScreen {
			m.searchMode = true
			m.searchQuery = ""
			m.filteredItems = m.items
			m.cursor = 0
		}
		// Global search from dashboard
		if m.screen == dashboardScreen {
			m.previousScreen = m.screen
			m.screen = globalSearchScreen
			m.searchMode = true
			m.searchQuery = ""
			m.cursor = 0
			// Load all items
			allItems, _ := m.store.GetItems()
			m.allItems = allItems
			m.filteredItems = allItems
		}
	}

	return m, nil
}

func (m *model) handleDown() int {
	max := 0
	switch m.screen {
	case dashboardScreen:
		max = 7 // 8 options (0-7)
	case typeListScreen:
		max = len(m.items) - 1
	case itemDetailScreen:
		max = 3 // 4 actions
	case categoriesScreen:
		max = len(m.categories) - 1
	case changeStatusScreen:
		max = len(m.statusOptions) - 1
	case deleteConfirmScreen:
		max = 1 // Yes/No
	case editItemScreen:
		max = len(m.editFieldsList) - 1
	case addItemScreen:
		if m.newItemStep == 0 {
			max = 5 // 6 types (game, anime, book, movie, series, manga)
		} else {
			max = len(m.newItemFieldsList) - 1
		}
	case addCategoryScreen:
		if m.newCategoryStep == 0 {
			max = 4 // 5 types (gaming, anime, reading, watching, manga)
		} else {
			max = 0 // Only name field
		}
	}

	if m.cursor < max {
		return m.cursor + 1
	}
	return m.cursor
}

func (m model) handleBack() (tea.Model, tea.Cmd) {
	switch m.screen {
	case typeListScreen, categoriesScreen:
		m.screen = dashboardScreen
		m.cursor = 0
		m.showMessage = false

	case itemDetailScreen:
		m.screen = typeListScreen
		m.cursor = 0
		m.selectedItem = nil

	case categoryDetailScreen:
		m.screen = categoriesScreen
		m.cursor = 0
		m.selectedCat = nil

	case addProgressScreen, changeStatusScreen, deleteConfirmScreen, editItemScreen, addItemScreen, addCategoryScreen:
		// Return to previous screen
		if m.previousScreen != 0 {
			m.screen = m.previousScreen
		} else if m.selectedItem != nil {
			m.screen = itemDetailScreen
		} else {
			m.screen = dashboardScreen
		}
		m.cursor = 0
		m.inputMode = false
		m.showMessage = false
	}

	return m, nil
}

func (m model) handleQuickAccess(key string) (tea.Model, tea.Cmd) {
	types := []models.ItemType{
		models.TypeAnime,
		models.TypeGame,
		models.TypeBook,
		models.TypeMovie,
		models.TypeSeries,
		models.TypeManga,
	}

	switch key {
	case "1", "2", "3", "4", "5", "6":
		idx := int(key[0] - '1')
		m.currentType = types[idx]
		m.screen = typeListScreen
		m.cursor = 0
		m.loadItemsByType()

	case "7":
		m.screen = categoriesScreen
		m.cursor = 0
		m.loadCategories()

	case "8":
		return m, tea.Quit
	}

	return m, nil
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.screen {
	case dashboardScreen:
		return m.handleQuickAccess(fmt.Sprintf("%d", m.cursor+1))

	case typeListScreen:
		if m.cursor < len(m.items) {
			m.selectedItem = &m.items[m.cursor]
			// Load progress
			progresses, err := m.store.GetProgressByItem(m.selectedItem.Title)
			if err != nil {
				m.err = err
				return m, nil
			}
			m.progresses = progresses
			m.screen = itemDetailScreen
			m.cursor = 0
		}

	case itemDetailScreen:
		switch m.cursor {
		case 0: // Add Progress
			m.screen = addProgressScreen
			m.inputMode = true
			m.inputField = "message"
			m.messageInput = ""
			m.detailsInput = ""

		case 1: // Change Status
			m.screen = changeStatusScreen
			m.statusCursor = 0
			m.loadStatusOptions()

		case 2: // Delete Item
			m.screen = deleteConfirmScreen

		case 3: // Back
			m.screen = typeListScreen
			m.cursor = 0
			m.selectedItem = nil
		}

	case categoriesScreen:
		if m.cursor < len(m.categories) {
			m.selectedCat = &m.categories[m.cursor]
			m.screen = categoryDetailScreen
			m.cursor = 0
			// Load items for this category
			m.loadItemsByCategory()
		}

	case changeStatusScreen:
		if m.cursor < len(m.statusOptions) && m.selectedItem != nil {
			newStatus := m.statusOptions[m.cursor]
			err := m.store.UpdateItemStatus(m.selectedItem.Title, newStatus)
			if err != nil {
				m.showMessage = true
				m.message = fmt.Sprintf("❌ Error: %v", err)
			} else {
				m.showMessage = true
				m.message = "✅ Status updated successfully!"
				// Reload items
				m.loadItemsByType()
			}
			m.screen = itemDetailScreen
			m.cursor = 0
		}

	case deleteConfirmScreen:
		if m.cursor == 0 && m.selectedItem != nil { // Yes
			err := m.store.DeleteItem(m.selectedItem.Title)
			if err != nil {
				m.showMessage = true
				m.message = fmt.Sprintf("❌ Error: %v", err)
				m.screen = itemDetailScreen
			} else {
				m.showMessage = true
				m.message = "✅ Item deleted successfully!"
				m.screen = typeListScreen
				m.selectedItem = nil
				m.loadItemsByType()
			}
		} else { // No
			m.screen = itemDetailScreen
		}
		m.cursor = 0

	case editItemScreen:
		// Enter to start editing the selected field
		m.inputMode = true

	case addItemScreen:
		if m.newItemStep == 0 {
			// Step 0: Select type
			types := []models.ItemType{
				models.TypeGame,
				models.TypeAnime,
				models.TypeBook,
				models.TypeMovie,
				models.TypeSeries,
				models.TypeManga,
			}
			if m.cursor < len(types) {
				m.newItemType = types[m.cursor]
				m.newItemStep = 1
				m.cursor = 0
				m.updateNewItemFields()
			}
		} else {
			// Step 1: Fill form - Enter to edit field
			m.inputMode = true
		}

	case addCategoryScreen:
		if m.newCategoryStep == 0 {
			// Step 0: Select type
			types := []string{"gaming", "anime", "reading", "watching", "manga"}
			if m.cursor < len(types) {
				m.newCategoryType = types[m.cursor]
				m.newCategoryStep = 1
				m.cursor = 0
				m.newCategoryName = ""
			}
		} else {
			// Step 1: Enter name - Enter to edit
			m.inputMode = true
		}
	}

	return m, nil
}

func (m *model) loadItemsByType() {
	items, err := m.store.GetItemsByType(m.currentType)
	if err != nil {
		m.err = err
		return
	}
	m.items = items
}

func (m *model) loadCategories() {
	categories, err := m.store.GetCategories()
	if err != nil {
		m.err = err
		return
	}
	m.categories = categories
}

func (m *model) loadItemsByCategory() {
	if m.selectedCat == nil {
		return
	}
	items, err := m.store.GetItemsByCategory(m.selectedCat.Name)
	if err != nil {
		m.err = err
		return
	}
	m.items = items
}

func (m *model) loadStatusOptions() {
	if m.selectedItem == nil {
		return
	}

	// Base statuses
	m.statusOptions = []models.ItemStatus{
		models.StatusBacklog,
		models.StatusCompleted,
		models.StatusAbandoned,
	}

	// Add type-specific status
	switch m.selectedItem.Type {
	case models.TypeGame:
		m.statusOptions = append([]models.ItemStatus{models.StatusPlaying}, m.statusOptions...)
	case models.TypeAnime, models.TypeMovie, models.TypeSeries:
		m.statusOptions = append([]models.ItemStatus{models.StatusWatching}, m.statusOptions...)
	case models.TypeBook, models.TypeManga:
		m.statusOptions = append([]models.ItemStatus{models.StatusReading}, m.statusOptions...)
	}
}

func (m *model) initEditMode() {
	if m.selectedItem == nil {
		return
	}

	m.editInputs = make(map[string]string)
	m.editFieldsList = []string{"title", "category"}

	// Pre-populate with current values
	m.editInputs["title"] = m.selectedItem.Title
	m.editInputs["category"] = m.selectedItem.CategoryName

	// Add type-specific fields
	switch m.selectedItem.Type {
	case models.TypeAnime:
		m.editFieldsList = append(m.editFieldsList, "studio", "episodes", "season", "year")
		m.editInputs["studio"] = m.selectedItem.Studio
		m.editInputs["episodes"] = fmt.Sprintf("%d", m.selectedItem.Episodes)
		m.editInputs["season"] = fmt.Sprintf("%d", m.selectedItem.Season)
		m.editInputs["year"] = fmt.Sprintf("%d", m.selectedItem.Year)

	case models.TypeBook:
		m.editFieldsList = append(m.editFieldsList, "author", "pages", "isbn")
		m.editInputs["author"] = m.selectedItem.Author
		m.editInputs["pages"] = fmt.Sprintf("%d", m.selectedItem.Pages)
		m.editInputs["isbn"] = m.selectedItem.ISBN

	case models.TypeGame:
		m.editFieldsList = append(m.editFieldsList, "platform", "release-year")
		m.editInputs["platform"] = m.selectedItem.Platform
		m.editInputs["release-year"] = fmt.Sprintf("%d", m.selectedItem.ReleaseYear)

	case models.TypeSeries:
		m.editFieldsList = append(m.editFieldsList, "director", "episodes")
		m.editInputs["director"] = m.selectedItem.Director
		m.editInputs["episodes"] = fmt.Sprintf("%d", m.selectedItem.Episodes)

	case models.TypeMovie:
		m.editFieldsList = append(m.editFieldsList, "director", "duration")
		m.editInputs["director"] = m.selectedItem.Director
		m.editInputs["duration"] = fmt.Sprintf("%d", m.selectedItem.Duration)

	case models.TypeManga:
		m.editFieldsList = append(m.editFieldsList, "volumes", "chapters")
		m.editInputs["volumes"] = fmt.Sprintf("%d", m.selectedItem.Volumes)
		m.editInputs["chapters"] = fmt.Sprintf("%d", m.selectedItem.Chapters)
	}
}

func (m *model) saveItemEdits() error {
	if m.selectedItem == nil {
		return fmt.Errorf("no item selected")
	}

	item := m.selectedItem.Item

	// Apply changes from editInputs
	item.Title = m.editInputs["title"]

	// Find new category if changed
	if m.editInputs["category"] != m.selectedItem.CategoryName {
		cat, err := m.store.GetCategoryByName(m.editInputs["category"])
		if err != nil {
			return fmt.Errorf("category not found: %s", m.editInputs["category"])
		}
		item.CategoryID = cat.ID
	}

	// Update type-specific fields
	switch item.Type {
	case models.TypeAnime:
		item.Studio = m.editInputs["studio"]
		if val := m.editInputs["episodes"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Episodes)
		}
		if val := m.editInputs["season"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Season)
		}
		if val := m.editInputs["year"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Year)
		}

	case models.TypeBook:
		item.Author = m.editInputs["author"]
		if val := m.editInputs["pages"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Pages)
		}
		item.ISBN = m.editInputs["isbn"]

	case models.TypeGame:
		item.Platform = m.editInputs["platform"]
		if val := m.editInputs["release-year"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.ReleaseYear)
		}

	case models.TypeSeries:
		item.Director = m.editInputs["director"]
		if val := m.editInputs["episodes"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Episodes)
		}

	case models.TypeMovie:
		item.Director = m.editInputs["director"]
		if val := m.editInputs["duration"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Duration)
		}

	case models.TypeManga:
		if val := m.editInputs["volumes"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Volumes)
		}
		if val := m.editInputs["chapters"]; val != "" && val != "0" {
			fmt.Sscanf(val, "%d", &item.Chapters)
		}
	}

	// Save to storage
	return m.store.UpdateItem(&item)
}

// Initialize add item mode
func (m *model) initAddItemMode() {
	m.newItemInputs = make(map[string]string)
	m.newItemFieldsList = []string{}
	m.newItemStep = 0 // Start with type selection
	m.cursor = 0
}

// Update fields list based on selected type
func (m *model) updateNewItemFields() {
	m.newItemFieldsList = []string{"title", "category"}
	m.newItemInputs["title"] = ""

	// Pre-fill category if coming from categoryDetailScreen
	if m.previousScreen == categoryDetailScreen && m.selectedCat != nil {
		m.newItemInputs["category"] = m.selectedCat.Name
	} else {
		m.newItemInputs["category"] = ""
	}

	// Add type-specific fields
	switch m.newItemType {
	case models.TypeAnime:
		m.newItemFieldsList = append(m.newItemFieldsList, "studio", "episodes", "season", "year")
		m.newItemInputs["studio"] = ""
		m.newItemInputs["episodes"] = ""
		m.newItemInputs["season"] = ""
		m.newItemInputs["year"] = ""

	case models.TypeBook:
		m.newItemFieldsList = append(m.newItemFieldsList, "author", "pages", "isbn")
		m.newItemInputs["author"] = ""
		m.newItemInputs["pages"] = ""
		m.newItemInputs["isbn"] = ""

	case models.TypeGame:
		m.newItemFieldsList = append(m.newItemFieldsList, "platform", "release-year")
		m.newItemInputs["platform"] = ""
		m.newItemInputs["release-year"] = ""

	case models.TypeSeries:
		m.newItemFieldsList = append(m.newItemFieldsList, "director", "episodes", "season", "year")
		m.newItemInputs["director"] = ""
		m.newItemInputs["episodes"] = ""
		m.newItemInputs["season"] = ""
		m.newItemInputs["year"] = ""

	case models.TypeMovie:
		m.newItemFieldsList = append(m.newItemFieldsList, "director", "duration", "year")
		m.newItemInputs["director"] = ""
		m.newItemInputs["duration"] = ""
		m.newItemInputs["year"] = ""

	case models.TypeManga:
		m.newItemFieldsList = append(m.newItemFieldsList, "author", "volumes", "chapters")
		m.newItemInputs["author"] = ""
		m.newItemInputs["volumes"] = ""
		m.newItemInputs["chapters"] = ""
	}

	// Load categories for this type
	cats, _ := m.store.GetCategories()
	m.newItemCategories = []models.Category{}
	for _, cat := range cats {
		// Filter by type - categories should match item type or be universal
		if cat.Type == string(m.newItemType) || cat.Type == "" {
			m.newItemCategories = append(m.newItemCategories, cat)
		}
	}
}

// Handle add item input mode
func (m model) handleAddItemInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.inputMode = false
		return m, nil

	case "enter":
		m.inputMode = false
		return m, nil

	case "backspace":
		// Edit current field
		if m.cursor < len(m.newItemFieldsList) {
			field := m.newItemFieldsList[m.cursor]
			if val := m.newItemInputs[field]; len(val) > 0 {
				m.newItemInputs[field] = val[:len(val)-1]
			}
		}

	default:
		// Add character to current field
		if len(msg.String()) == 1 && m.cursor < len(m.newItemFieldsList) {
			field := m.newItemFieldsList[m.cursor]
			m.newItemInputs[field] += msg.String()
		}
	}

	return m, nil
}

// Save new item
func (m *model) saveNewItem() error {
	// Validate required fields
	title := strings.TrimSpace(m.newItemInputs["title"])
	if title == "" {
		return fmt.Errorf("title is required")
	}

	categoryName := strings.TrimSpace(m.newItemInputs["category"])
	if categoryName == "" {
		return fmt.Errorf("category is required")
	}

	// Get or create category
	cat, err := m.store.GetCategoryByName(categoryName)
	if err != nil {
		// Category doesn't exist, create it
		cat, err = m.store.AddCategory(categoryName, string(m.newItemType))
		if err != nil {
			return fmt.Errorf("failed to create category: %v", err)
		}
	}

	// Create new item
	item := &models.Item{
		Title:      title,
		CategoryID: cat.ID,
		Type:       m.newItemType,
		Status:     models.StatusBacklog,
	}

	// Set type-specific fields
	switch m.newItemType {
	case models.TypeAnime:
		item.Studio = m.newItemInputs["studio"]
		fmt.Sscanf(m.newItemInputs["episodes"], "%d", &item.Episodes)
		fmt.Sscanf(m.newItemInputs["season"], "%d", &item.Season)
		fmt.Sscanf(m.newItemInputs["year"], "%d", &item.Year)

	case models.TypeBook:
		item.Author = m.newItemInputs["author"]
		fmt.Sscanf(m.newItemInputs["pages"], "%d", &item.Pages)
		item.ISBN = m.newItemInputs["isbn"]

	case models.TypeGame:
		item.Platform = m.newItemInputs["platform"]
		fmt.Sscanf(m.newItemInputs["release-year"], "%d", &item.ReleaseYear)

	case models.TypeSeries:
		item.Director = m.newItemInputs["director"]
		fmt.Sscanf(m.newItemInputs["episodes"], "%d", &item.Episodes)
		fmt.Sscanf(m.newItemInputs["season"], "%d", &item.Season)
		fmt.Sscanf(m.newItemInputs["year"], "%d", &item.Year)

	case models.TypeMovie:
		item.Director = m.newItemInputs["director"]
		fmt.Sscanf(m.newItemInputs["duration"], "%d", &item.Duration)
		fmt.Sscanf(m.newItemInputs["year"], "%d", &item.Year)

	case models.TypeManga:
		item.Author = m.newItemInputs["author"]
		fmt.Sscanf(m.newItemInputs["volumes"], "%d", &item.Volumes)
		fmt.Sscanf(m.newItemInputs["chapters"], "%d", &item.Chapters)
	}

	// Save to storage
	_, err = m.store.AddItem(item)
	return err
}

// Initialize add category mode
func (m *model) initAddCategoryMode() {
	m.newCategoryStep = 0
	m.newCategoryType = ""
	m.newCategoryName = ""
	m.cursor = 0
}

// Handle add category input mode
func (m model) handleAddCategoryInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.inputMode = false
		return m, nil

	case "enter":
		m.inputMode = false
		return m, nil

	case "backspace":
		if len(m.newCategoryName) > 0 {
			m.newCategoryName = m.newCategoryName[:len(m.newCategoryName)-1]
		}

	default:
		// Add character to name
		if len(msg.String()) == 1 {
			m.newCategoryName += msg.String()
		}
	}

	return m, nil
}

// Save new category
func (m *model) saveNewCategory() error {
	// Validate required fields
	name := strings.TrimSpace(m.newCategoryName)
	if name == "" {
		return fmt.Errorf("category name is required")
	}

	if m.newCategoryType == "" {
		return fmt.Errorf("category type is required")
	}

	// Create category
	_, err := m.store.AddCategory(name, m.newCategoryType)
	return err
}

// View renders the UI
func (m model) View() string {
	if m.err != nil {
		return fmt.Sprintf("\n❌ Error: %v\n\nPress q to quit.\n", m.err)
	}

	switch m.screen {
	case dashboardScreen:
		return m.renderDashboard()
	case typeListScreen:
		return m.renderTypeList()
	case itemDetailScreen:
		return m.renderItemDetail()
	case categoriesScreen:
		return m.renderCategories()
	case categoryDetailScreen:
		return m.renderCategoryDetail()
	case addProgressScreen:
		return m.renderAddProgress()
	case changeStatusScreen:
		return m.renderChangeStatus()
	case deleteConfirmScreen:
		return m.renderDeleteConfirm()
	case editItemScreen:
		return m.renderEditItem()
	case addItemScreen:
		return m.renderAddItem()
	case addCategoryScreen:
		return m.renderAddCategory()
	case globalSearchScreen:
		return m.renderGlobalSearch()
	}

	return "Unknown screen"
}

func (m model) renderDashboard() string {
	var s strings.Builder

	// Title
	title := ui.TitleStyle.Render("🎯 ProgressTrack - Dashboard")
	s.WriteString(title)
	s.WriteString("\n\n")

	// Overview section
	s.WriteString(ui.SubtitleStyle.Render("📊 Your Progress Overview"))
	s.WriteString("\n\n")

	// Stats for each type
	types := []struct {
		t     models.ItemType
		emoji string
		name  string
	}{
		{models.TypeAnime, "🎌", "Anime"},
		{models.TypeGame, "🎮", "Games"},
		{models.TypeBook, "📚", "Books"},
		{models.TypeMovie, "🎬", "Movies"},
		{models.TypeSeries, "📺", "Series"},
		{models.TypeManga, "📖", "Manga"},
	}

	// Table header
	s.WriteString(ui.MutedStyle.Render("  ┌────────────────────────────────────────────────────────────┐"))
	s.WriteString("\n")
	s.WriteString(ui.MutedStyle.Render("  │ Type        │ Status        │ In Progress │ Total      │"))
	s.WriteString("\n")
	s.WriteString(ui.MutedStyle.Render("  ├────────────────────────────────────────────────────────────┤"))
	s.WriteString("\n")

	for _, t := range types {
		stats := m.stats[t.t]
		statusLabel := m.getStatusLabel(t.t)

		// Format table row with proper alignment
		line := fmt.Sprintf("  │ %s %-7s │ %-13s │ %11d │ %10d │",
			t.emoji,
			t.name,
			statusLabel,
			stats.inProgress,
			stats.total,
		)

		style := ui.GetTypeStyle(string(t.t))
		s.WriteString(style.Render(line))
		s.WriteString("\n")
	}

	// Table footer
	s.WriteString(ui.MutedStyle.Render("  └────────────────────────────────────────────────────────────┘"))
	s.WriteString("\n")

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	// Quick access menu
	s.WriteString(ui.SubtitleStyle.Render("⚡ Quick Access"))
	s.WriteString("\n\n")

	options := []string{
		"1. View Anime",
		"2. View Games",
		"3. View Books",
		"4. View Movies",
		"5. View Series",
		"6. View Manga",
		"7. View All Categories",
		"8. Exit",
	}

	for i, opt := range options {
		cursor := "  "
		if m.cursor == i {
			cursor = "▶ "
			s.WriteString(ui.BoldStyle.Render(cursor + opt))
		} else {
			s.WriteString(ui.MutedStyle.Render(cursor + opt))
		}
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(ui.MutedStyle.Render("💡 1-8=Quick jump │ /=Global search │ N=New item │ C=New category │ q=Quit"))
	s.WriteString("\n")

	return s.String()
}

func (m model) getStatusLabel(t models.ItemType) string {
	switch t {
	case models.TypeGame:
		return "playing"
	case models.TypeAnime, models.TypeMovie, models.TypeSeries:
		return "watching"
	case models.TypeBook, models.TypeManga:
		return "reading"
	default:
		return "in-progress"
	}
}

func (m model) renderTypeList() string {
	var s strings.Builder

	// Title
	typeInfo := m.getTypeInfo()
	itemsToShow := m.items
	if m.searchMode && m.filteredItems != nil {
		itemsToShow = m.filteredItems
	}

	title := ui.TitleStyle.Render(fmt.Sprintf("%s Your %s (%d items)", typeInfo.emoji, typeInfo.name, len(m.items)))
	s.WriteString(title)
	s.WriteString("\n\n")

	// Search bar if active
	if m.searchMode {
		s.WriteString(ui.InfoStyle.Render("🔍 Search: ") + ui.BoldStyle.Render(m.searchQuery+"_"))
		s.WriteString(ui.MutedStyle.Render(fmt.Sprintf(" (%d results)", len(itemsToShow))))
		s.WriteString("\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")
	}

	if len(itemsToShow) == 0 {
		if m.searchMode {
			s.WriteString(ui.WarningStyle.Render(fmt.Sprintf("📭 No results for '%s'", m.searchQuery)))
		} else {
			s.WriteString(ui.WarningStyle.Render("📭 No items found."))
			s.WriteString("\n\n")
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("💡 Add one with: ptrack add item \"<title>\" -c \"<category>\" -t %s", m.currentType)))
		}
		s.WriteString("\n")
	} else {
		for i, item := range itemsToShow {
			cursor := "  "
			if m.cursor == i {
				cursor = "▶ "
			}

			statusIcon := m.getStatusIcon(item.Status)
			idStr := ui.IDStyle.Render(fmt.Sprintf("[%d]", i+1))
			titleStyle := ui.GetTypeStyle(string(item.Type))
			titleStr := titleStyle.Render(item.Title)
			categoryStr := ui.MutedStyle.Render(fmt.Sprintf("📂 %s", item.CategoryName))

			line := fmt.Sprintf("%s%s %s %-35s %s", cursor, idStr, statusIcon, titleStr, categoryStr)

			if m.cursor == i {
				s.WriteString(ui.BoldStyle.Render(line))
			} else {
				s.WriteString(line)
			}
			s.WriteString("\n")
		}
	}

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	if m.searchMode {
		s.WriteString(ui.MutedStyle.Render("💡 Type to search │ Enter=Select │ ESC=Cancel search"))
	} else if len(m.items) > 0 {
		s.WriteString(ui.MutedStyle.Render("💡 /=Search │ Enter=Details │ A=Add Progress │ S=Status │ D=Delete │ ESC=Back"))
	} else {
		s.WriteString(ui.MutedStyle.Render("💡 Press ESC or q to go back"))
	}
	s.WriteString("\n")

	if m.showMessage {
		s.WriteString("\n")
		s.WriteString(m.message)
		s.WriteString("\n")
	}

	return s.String()
}

func (m model) getTypeInfo() struct {
	emoji string
	name  string
} {
	types := map[models.ItemType]struct {
		emoji string
		name  string
	}{
		models.TypeAnime:  {"🎌", "Anime"},
		models.TypeGame:   {"🎮", "Games"},
		models.TypeBook:   {"📚", "Books"},
		models.TypeMovie:  {"🎬", "Movies"},
		models.TypeSeries: {"📺", "Series"},
		models.TypeManga:  {"📖", "Manga"},
	}

	if info, ok := types[m.currentType]; ok {
		return info
	}
	return struct {
		emoji string
		name  string
	}{"📦", "Items"}
}

func (m model) getStatusIcon(status models.ItemStatus) string {
	icons := map[models.ItemStatus]string{
		models.StatusBacklog:    ui.StatusBacklogStyle.Render("󰃰 "),
		models.StatusPlaying:    ui.StatusPlayingStyle.Render(" "),
		models.StatusWatching:   ui.StatusWatchingStyle.Render(" "),
		models.StatusReading:    ui.StatusReadingStyle.Render(" "),
		models.StatusInProgress: ui.InfoStyle.Render(" "),
		models.StatusCompleted:  ui.StatusCompletedStyle.Render(" "),
		models.StatusAbandoned:  ui.StatusAbandonedStyle.Render(" "),
	}

	if icon, ok := icons[status]; ok {
		return icon
	}
	return ui.MutedStyle.Render("󰋗 ")
}

func (m model) renderItemDetail() string {
	if m.selectedItem == nil {
		return "❌ No item selected\n\nPress ESC to go back\n"
	}

	var s strings.Builder

	// Title
	title := ui.TitleStyle.Render(fmt.Sprintf("📜 %s", m.selectedItem.Title))
	s.WriteString(title)
	s.WriteString("\n\n")

	// Item info
	typeStyle := ui.GetTypeStyle(string(m.selectedItem.Type))
	s.WriteString(fmt.Sprintf("  Type: %s\n", typeStyle.Render(string(m.selectedItem.Type))))
	s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Category: %s\n", m.selectedItem.CategoryName)))
	s.WriteString(fmt.Sprintf("  Status: %s\n", m.getStatusStyled(m.selectedItem.Status)))

	// Type-specific fields
	m.renderTypeSpecificFields(&s)

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	// Progress history
	if len(m.progresses) == 0 {
		s.WriteString(ui.WarningStyle.Render("📭 No progress entries yet."))
		s.WriteString("\n\n")
		s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("💡 Add progress with: ptrack add p \"%s\" -m \"message\"", m.selectedItem.Title)))
		s.WriteString("\n\n")
	} else {
		s.WriteString(ui.SubtitleStyle.Render(fmt.Sprintf("📊 Progress History (%d entries)", len(m.progresses))))
		s.WriteString("\n\n")

		// Show all entries (newest first)
		count := len(m.progresses)

		for i := count - 1; i >= 0; i-- {
			p := m.progresses[i]
			dateStr := ui.InfoStyle.Render(fmt.Sprintf("  🕒 %s", p.CreatedAt.Format("2006-01-02 15:04:05")))
			s.WriteString(dateStr)
			s.WriteString("\n")

			// Wrap message text to fit within 80 characters (matching separator line)
			wrappedMsg := ui.WrapText(p.Message, 76, "     ")
			msgStr := ui.BoldStyle.Render(fmt.Sprintf("  💬 %s", wrappedMsg))
			s.WriteString(msgStr)
			s.WriteString("\n")

			if p.Details != "" {
				// Wrap details text to fit within 80 characters (matching separator line)
				wrappedDetails := ui.WrapText(p.Details, 76, "     ")
				detailStr := ui.MutedStyle.Render(fmt.Sprintf("  📋 %s", wrappedDetails))
				s.WriteString(detailStr)
				s.WriteString("\n")
			}

			if i > 0 {
				s.WriteString("\n")
			}
		}
	}

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	// Actions menu
	s.WriteString(ui.SubtitleStyle.Render("⚙️  Actions"))
	s.WriteString("\n\n")

	actions := []string{
		"1. Add Progress",
		"2. Change Status",
		"3. Delete Item",
		"4. Back",
	}

	for i, action := range actions {
		cursor := "  "
		if m.cursor == i {
			cursor = "▶ "
			s.WriteString(ui.BoldStyle.Render(cursor + action))
		} else {
			s.WriteString(ui.MutedStyle.Render(cursor + action))
		}
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(ui.MutedStyle.Render("💡 1-4 to select action, ESC to go back"))
	s.WriteString("\n")

	if m.showMessage {
		s.WriteString("\n")
		s.WriteString(m.message)
		s.WriteString("\n")
	}

	return s.String()
}

func (m model) renderTypeSpecificFields(s *strings.Builder) {
	item := m.selectedItem
	if item == nil {
		return
	}

	switch item.Type {
	case models.TypeAnime:
		if item.Studio != "" {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Studio: %s\n", item.Studio)))
		}
		if item.Episodes > 0 {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Episodes: %d\n", item.Episodes)))
		}
		if item.Year > 0 {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Year: %d\n", item.Year)))
		}

	case models.TypeBook:
		if item.Author != "" {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Author: %s\n", item.Author)))
		}
		if item.Pages > 0 {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Pages: %d\n", item.Pages)))
		}

	case models.TypeGame:
		if item.Platform != "" {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Platform: %s\n", item.Platform)))
		}

	case models.TypeSeries:
		if item.Episodes > 0 {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Episodes: %d\n", item.Episodes)))
		}

	case models.TypeManga:
		if item.Volumes > 0 {
			s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Volumes: %d\n", item.Volumes)))
		}
	}
}

func (m model) getStatusStyled(status models.ItemStatus) string {
	styles := map[models.ItemStatus]lipgloss.Style{
		models.StatusBacklog:    ui.StatusBacklogStyle,
		models.StatusPlaying:    ui.StatusPlayingStyle,
		models.StatusWatching:   ui.StatusWatchingStyle,
		models.StatusReading:    ui.StatusReadingStyle,
		models.StatusInProgress: ui.InfoStyle,
		models.StatusCompleted:  ui.StatusCompletedStyle,
		models.StatusAbandoned:  ui.StatusAbandonedStyle,
	}

	icon := m.getStatusIcon(status)
	if style, ok := styles[status]; ok {
		return icon + style.Render(string(status))
	}
	return icon + string(status)
}

func (m model) renderCategories() string {
	var s strings.Builder

	title := ui.TitleStyle.Render(fmt.Sprintf("📁 Your Categories (%d)", len(m.categories)))
	s.WriteString(title)
	s.WriteString("\n\n")

	if len(m.categories) == 0 {
		s.WriteString(ui.WarningStyle.Render("📭 No categories found."))
		s.WriteString("\n\n")
		s.WriteString(ui.MutedStyle.Render("💡 Add one with: ptrack add category \"<name>\" --type <type>"))
		s.WriteString("\n")
	} else {
		// Group by type
		typeGroups := make(map[string][]models.Category)
		for _, cat := range m.categories {
			typeGroups[cat.Type] = append(typeGroups[cat.Type], cat)
		}

		types := []string{"gaming", "anime", "reading", "watching", "manga"}
		for _, catType := range types {
			cats := typeGroups[catType]
			if len(cats) == 0 {
				continue
			}

			typeStyle := ui.GetTypeStyle(catType)
			s.WriteString(typeStyle.Render(fmt.Sprintf("  %s (%d)", catType, len(cats))))
			s.WriteString("\n")

			for _, cat := range cats {
				s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("    • %s", cat.Name)))
				s.WriteString("\n")
			}
			s.WriteString("\n")
		}
	}

	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")
	s.WriteString(ui.MutedStyle.Render("💡 Press N to add new item │ C to create category │ ESC or q to go back"))
	s.WriteString("\n")

	return s.String()
}

func (m model) renderCategoryDetail() string {
	if m.selectedCat == nil {
		return "❌ No category selected\n\nPress ESC to go back\n"
	}

	var s strings.Builder

	itemsToShow := m.items
	if m.searchMode && m.filteredItems != nil {
		itemsToShow = m.filteredItems
	}

	title := ui.TitleStyle.Render(fmt.Sprintf("📁 %s", m.selectedCat.Name))
	s.WriteString(title)
	s.WriteString("\n\n")

	s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Type: %s\n", m.selectedCat.Type)))
	s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("  Items: %d\n", len(m.items))))

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	// Search bar if active
	if m.searchMode {
		s.WriteString(ui.InfoStyle.Render("🔍 Search: ") + ui.BoldStyle.Render(m.searchQuery+"_"))
		s.WriteString(ui.MutedStyle.Render(fmt.Sprintf(" (%d results)", len(itemsToShow))))
		s.WriteString("\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")
	}

	if len(itemsToShow) == 0 {
		if m.searchMode {
			s.WriteString(ui.WarningStyle.Render(fmt.Sprintf("📭 No results for '%s'", m.searchQuery)))
		} else {
			s.WriteString(ui.WarningStyle.Render("📭 No items in this category."))
		}
		s.WriteString("\n")
	} else {
		for i, item := range itemsToShow {
			cursor := "  "
			if m.cursor == i {
				cursor = "▶ "
			}

			statusIcon := m.getStatusIcon(item.Status)
			titleStyle := ui.GetTypeStyle(string(item.Type))
			line := fmt.Sprintf("%s%s %s", cursor, statusIcon, titleStyle.Render(item.Title))

			if m.cursor == i {
				s.WriteString(ui.BoldStyle.Render(line))
			} else {
				s.WriteString(line)
			}
			s.WriteString("\n")
		}
	}

	s.WriteString("\n")
	if m.searchMode {
		s.WriteString(ui.MutedStyle.Render("💡 Type to search │ Enter=Select │ ESC=Cancel search"))
	} else {
		s.WriteString(ui.MutedStyle.Render("💡 /=Search │ N=Add item │ ESC=Back"))
	}
	s.WriteString("\n")

	return s.String()
}

func (m model) renderAddProgress() string {
	if m.selectedItem == nil {
		return "❌ No item selected\n\nPress ESC to go back\n"
	}

	var s strings.Builder

	title := ui.TitleStyle.Render(fmt.Sprintf("💬 Add Progress: %s", m.selectedItem.Title))
	s.WriteString(title)
	s.WriteString("\n\n")

	// Message field
	s.WriteString(ui.BoldStyle.Render("Message (required):"))
	s.WriteString("\n")
	if m.inputField == "message" {
		s.WriteString(ui.InfoStyle.Render("▶ " + m.messageInput + "_"))
	} else {
		s.WriteString(ui.MutedStyle.Render("  " + m.messageInput))
	}
	s.WriteString("\n\n")

	// Details field
	s.WriteString(ui.BoldStyle.Render("Details (optional):"))
	s.WriteString("\n")
	if m.inputField == "details" {
		s.WriteString(ui.InfoStyle.Render("▶ " + m.detailsInput + "_"))
	} else {
		s.WriteString(ui.MutedStyle.Render("  " + m.detailsInput))
	}
	s.WriteString("\n\n")

	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")
	s.WriteString(ui.MutedStyle.Render("💡 Tab=Next field │ Enter=Save │ ESC=Cancel"))
	s.WriteString("\n")

	if m.showMessage {
		s.WriteString("\n")
		s.WriteString(m.message)
		s.WriteString("\n")
	}

	return s.String()
}

func (m model) renderChangeStatus() string {
	if m.selectedItem == nil {
		return "❌ No item selected\n\nPress ESC to go back\n"
	}

	var s strings.Builder

	title := ui.TitleStyle.Render(fmt.Sprintf("🔄 Change Status: %s", m.selectedItem.Title))
	s.WriteString(title)
	s.WriteString("\n\n")

	s.WriteString(ui.MutedStyle.Render(fmt.Sprintf("Current status: %s", m.getStatusStyled(m.selectedItem.Status))))
	s.WriteString("\n\n")

	s.WriteString(ui.BoldStyle.Render("Select new status:"))
	s.WriteString("\n\n")

	for i, status := range m.statusOptions {
		cursor := "  "
		if m.cursor == i {
			cursor = "▶ "
		}

		line := cursor + m.getStatusStyled(status)
		if m.cursor == i {
			s.WriteString(ui.BoldStyle.Render(line))
		} else {
			s.WriteString(line)
		}
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")
	s.WriteString(ui.MutedStyle.Render("💡 ↑↓ to select, Enter to confirm, ESC to cancel"))
	s.WriteString("\n")

	if m.showMessage {
		s.WriteString("\n")
		s.WriteString(m.message)
		s.WriteString("\n")
	}

	return s.String()
}

func (m model) renderDeleteConfirm() string {
	if m.selectedItem == nil {
		return "❌ No item selected\n\nPress ESC to go back\n"
	}

	var s strings.Builder

	title := ui.TitleStyle.Render("⚠️  Confirm Delete")
	s.WriteString(title)
	s.WriteString("\n\n")

	s.WriteString(ui.WarningStyle.Render(fmt.Sprintf("Are you sure you want to delete \"%s\"?", m.selectedItem.Title)))
	s.WriteString("\n")
	s.WriteString(ui.DangerStyle.Render("This will also delete ALL progress entries for this item!"))
	s.WriteString("\n\n")

	s.WriteString(ui.BoldStyle.Render("This action cannot be undone."))
	s.WriteString("\n\n")

	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	options := []string{"Yes, delete", "No, cancel"}
	for i, opt := range options {
		cursor := "  "
		if m.cursor == i {
			cursor = "▶ "
			if i == 0 {
				s.WriteString(ui.DangerStyle.Render(cursor + opt))
			} else {
				s.WriteString(ui.SuccessStyle.Render(cursor + opt))
			}
		} else {
			s.WriteString(ui.MutedStyle.Render(cursor + opt))
		}
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(ui.MutedStyle.Render("💡 ↑↓ to select, Enter to confirm, ESC to cancel"))
	s.WriteString("\n")

	return s.String()
}

func (m model) renderEditItem() string {
	if m.selectedItem == nil {
		return "❌ No item selected\n\nPress ESC to go back\n"
	}

	var s strings.Builder

	typeStyle := ui.GetTypeStyle(string(m.selectedItem.Type))
	title := ui.TitleStyle.Render(fmt.Sprintf("✏️  Edit: %s", m.selectedItem.Title))
	s.WriteString(title)
	s.WriteString("\n\n")

	s.WriteString(ui.MutedStyle.Render("  Navigate with ↑↓, edit with Enter, save with Ctrl+S, cancel with ESC"))
	s.WriteString("\n\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	// Render form fields
	for i, field := range m.editFieldsList {
		cursor := "  "
		if m.cursor == i {
			cursor = "▶ "
		}

		label := strings.Title(field) + ":"
		value := m.editInputs[field]

		// Handle empty numeric values
		if value == "0" && (field == "episodes" || field == "pages" || field == "season" || field == "year" || field == "release-year" || field == "duration" || field == "volumes" || field == "chapters") {
			value = ""
		}

		if m.cursor == i && m.inputMode {
			// Active edit mode
			s.WriteString(typeStyle.Render(cursor + label))
			s.WriteString("\n")
			s.WriteString(ui.BoldStyle.Render("  " + value + "_"))
		} else {
			// Display mode
			if m.cursor == i {
				s.WriteString(typeStyle.Render(cursor + label))
			} else {
				s.WriteString(ui.MutedStyle.Render(cursor + label))
			}
			s.WriteString(" ")
			if value == "" {
				s.WriteString(ui.MutedStyle.Render("(empty)"))
			} else {
				s.WriteString(ui.InfoStyle.Render(value))
			}
		}
		s.WriteString("\n")
	}

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	if m.showMessage {
		s.WriteString(m.message)
		s.WriteString("\n\n")
	}

	s.WriteString(ui.MutedStyle.Render("💡 Enter=Edit field │ Ctrl+S=Save changes │ ESC=Cancel"))
	s.WriteString("\n")

	return s.String()
}

func (m model) renderAddItem() string {
	var s strings.Builder

	if m.newItemStep == 0 {
		// Step 0: Select type
		title := ui.TitleStyle.Render("➕ Add New Item")
		s.WriteString(title)
		s.WriteString("\n\n")

		s.WriteString(ui.MutedStyle.Render("  Select the type of item you want to add"))
		s.WriteString("\n\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")

		types := []struct {
			t     models.ItemType
			emoji string
			name  string
		}{
			{models.TypeGame, "🎮", "Game"},
			{models.TypeAnime, "🎌", "Anime"},
			{models.TypeBook, "📚", "Book"},
			{models.TypeMovie, "🎬", "Movie"},
			{models.TypeSeries, "📺", "Series"},
			{models.TypeManga, "📖", "Manga"},
		}

		for i, t := range types {
			cursor := "  "
			if m.cursor == i {
				cursor = "▶ "
			}

			typeStyle := ui.GetTypeStyle(string(t.t))
			line := fmt.Sprintf("%s%s %s", cursor, t.emoji, t.name)

			if m.cursor == i {
				s.WriteString(typeStyle.Render(line))
			} else {
				s.WriteString(ui.MutedStyle.Render(line))
			}
			s.WriteString("\n")
		}

		s.WriteString("\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")
		s.WriteString(ui.MutedStyle.Render("💡 Press Enter to select │ ESC to cancel"))
		s.WriteString("\n")

	} else {
		// Step 1: Fill form
		typeStyle := ui.GetTypeStyle(string(m.newItemType))

		typeEmoji := "📝"
		typeName := string(m.newItemType)
		switch m.newItemType {
		case models.TypeGame:
			typeEmoji = "🎮"
			typeName = "Game"
		case models.TypeAnime:
			typeEmoji = "🎌"
			typeName = "Anime"
		case models.TypeBook:
			typeEmoji = "📚"
			typeName = "Book"
		case models.TypeMovie:
			typeEmoji = "🎬"
			typeName = "Movie"
		case models.TypeSeries:
			typeEmoji = "📺"
			typeName = "Series"
		case models.TypeManga:
			typeEmoji = "📖"
			typeName = "Manga"
		}

		title := ui.TitleStyle.Render(fmt.Sprintf("➕ Add New %s %s", typeEmoji, typeName))
		s.WriteString(title)
		s.WriteString("\n\n")

		s.WriteString(ui.MutedStyle.Render("  Navigate with ↑↓, edit with Enter, save with Ctrl+S, cancel with ESC"))
		s.WriteString("\n\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")

		// Render form fields
		for i, field := range m.newItemFieldsList {
			cursor := "  "
			if m.cursor == i {
				cursor = "▶ "
			}

			label := strings.Title(field) + ":"
			if field == "release-year" {
				label = "Release Year:"
			}

			value := m.newItemInputs[field]

			// Mark required fields
			required := ""
			if field == "title" || field == "category" {
				required = " *"
			}

			if m.cursor == i && m.inputMode {
				// Active edit mode
				s.WriteString(typeStyle.Render(cursor + label + required))
				s.WriteString("\n")
				s.WriteString(ui.BoldStyle.Render("  " + value + "_"))
			} else {
				// Display mode
				if m.cursor == i {
					s.WriteString(typeStyle.Render(cursor + label + required))
				} else {
					s.WriteString(ui.MutedStyle.Render(cursor + label + required))
				}
				s.WriteString(" ")
				if value == "" {
					if required != "" {
						s.WriteString(ui.DangerStyle.Render("(required)"))
					} else {
						s.WriteString(ui.MutedStyle.Render("(optional)"))
					}
				} else {
					s.WriteString(ui.InfoStyle.Render(value))
				}
			}
			s.WriteString("\n")
		}

		s.WriteString("\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")

		if m.showMessage {
			s.WriteString(m.message)
			s.WriteString("\n\n")
		}

		// Show available categories hint for category field
		if len(m.newItemCategories) > 0 && m.cursor == 1 { // category is second field
			s.WriteString(ui.MutedStyle.Render("  💡 Existing categories: "))
			catNames := []string{}
			for _, cat := range m.newItemCategories {
				catNames = append(catNames, cat.Name)
			}
			if len(catNames) > 0 {
				s.WriteString(ui.InfoStyle.Render(strings.Join(catNames, ", ")))
			}
			s.WriteString("\n\n")
		}

		s.WriteString(ui.MutedStyle.Render("💡 Enter=Edit field │ Ctrl+S=Save item │ ESC=Cancel"))
		s.WriteString("\n")
		s.WriteString(ui.MutedStyle.Render("   Fields marked with * are required"))
		s.WriteString("\n")
	}

	return s.String()
}

func (m model) renderAddCategory() string {
	var s strings.Builder

	if m.newCategoryStep == 0 {
		// Step 0: Select type
		title := ui.TitleStyle.Render("📂 Create New Category")
		s.WriteString(title)
		s.WriteString("\n\n")

		s.WriteString(ui.MutedStyle.Render("  Select the category type"))
		s.WriteString("\n\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")

		types := []struct {
			t     string
			emoji string
			name  string
			desc  string
		}{
			{"gaming", "🎮", "Gaming", "For video games"},
			{"anime", "🎌", "Anime", "For Japanese animation"},
			{"reading", "📚", "Reading", "For books"},
			{"watching", "📺", "Watching", "For movies and TV series"},
			{"manga", "📖", "Manga", "For Japanese comics"},
		}

		for i, t := range types {
			cursor := "  "
			if m.cursor == i {
				cursor = "▶ "
			}

			// Map type to color style
			typeColor := map[string]string{
				"gaming":   "game",
				"reading":  "book",
				"watching": "movie",
				"manga":    "manga",
				"anime":    "anime",
			}

			typeStyle := ui.GetTypeStyle(typeColor[t.t])
			line := fmt.Sprintf("%s%s %s", cursor, t.emoji, t.name)

			if m.cursor == i {
				s.WriteString(typeStyle.Render(line))
				s.WriteString(" ")
				s.WriteString(ui.MutedStyle.Render("- " + t.desc))
			} else {
				s.WriteString(ui.MutedStyle.Render(line))
				s.WriteString(" ")
				s.WriteString(ui.MutedStyle.Render("- " + t.desc))
			}
			s.WriteString("\n")
		}

		s.WriteString("\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")
		s.WriteString(ui.MutedStyle.Render("💡 Press Enter to select │ ESC to cancel"))
		s.WriteString("\n")

	} else {
		// Step 1: Enter name
		// Map type to emoji and color
		typeEmoji := map[string]string{
			"gaming":   "🎮",
			"reading":  "📚",
			"watching": "📺",
			"manga":    "📖",
			"anime":    "🎌",
		}

		typeColor := map[string]string{
			"gaming":   "game",
			"reading":  "book",
			"watching": "movie",
			"manga":    "manga",
			"anime":    "anime",
		}

		typeStyle := ui.GetTypeStyle(typeColor[m.newCategoryType])
		typeName := strings.Title(m.newCategoryType)

		title := ui.TitleStyle.Render(fmt.Sprintf("📂 Create New Category - %s %s", typeEmoji[m.newCategoryType], typeName))
		s.WriteString(title)
		s.WriteString("\n\n")

		s.WriteString(ui.MutedStyle.Render("  Enter category name, then save with Ctrl+S"))
		s.WriteString("\n\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")

		// Name field
		label := "Category Name: *"

		if m.inputMode {
			// Active edit mode
			s.WriteString(typeStyle.Render("  ▶ " + label))
			s.WriteString("\n")
			s.WriteString(ui.BoldStyle.Render("  " + m.newCategoryName + "_"))
		} else {
			// Display mode
			s.WriteString(typeStyle.Render("  ▶ " + label))
			s.WriteString(" ")
			if m.newCategoryName == "" {
				s.WriteString(ui.DangerStyle.Render("(required)"))
			} else {
				s.WriteString(ui.InfoStyle.Render(m.newCategoryName))
			}
		}
		s.WriteString("\n")

		s.WriteString("\n")
		s.WriteString(ui.Separator("─", 80))
		s.WriteString("\n\n")

		if m.showMessage {
			s.WriteString(m.message)
			s.WriteString("\n\n")
		}

		// Show examples
		examples := map[string][]string{
			"gaming":   {"PlayStation 5", "Nintendo Switch", "Xbox Series X", "PC Games"},
			"anime":    {"Crunchyroll", "Netflix Anime", "Funimation"},
			"reading":  {"Fantasy", "Sci-Fi", "Mystery", "Non-Fiction"},
			"watching": {"Netflix", "Prime Video", "Disney+", "HBO Max"},
			"manga":    {"Shonen Jump", "Seinen", "Shojo"},
		}

		if exampleList, ok := examples[m.newCategoryType]; ok {
			s.WriteString(ui.MutedStyle.Render("  💡 Example names: "))
			s.WriteString(ui.InfoStyle.Render(strings.Join(exampleList, ", ")))
			s.WriteString("\n\n")
		}

		s.WriteString(ui.MutedStyle.Render("💡 Enter=Edit name │ Ctrl+S=Save category │ ESC=Cancel"))
		s.WriteString("\n")
		s.WriteString(ui.MutedStyle.Render("   Field marked with * is required"))
		s.WriteString("\n")
	}

	return s.String()
}

func (m model) renderGlobalSearch() string {
	var s strings.Builder

	title := ui.TitleStyle.Render("🔍 Global Search - Search All Items")
	s.WriteString(title)
	s.WriteString("\n\n")

	// Search bar
	s.WriteString(ui.InfoStyle.Render("Search: ") + ui.BoldStyle.Render(m.searchQuery+"_"))
	s.WriteString(ui.MutedStyle.Render(fmt.Sprintf(" (%d results)", len(m.filteredItems))))
	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	if len(m.filteredItems) == 0 {
		if m.searchQuery == "" {
			s.WriteString(ui.MutedStyle.Render("💡 Start typing to search across all your items..."))
		} else {
			s.WriteString(ui.WarningStyle.Render(fmt.Sprintf("📭 No results for '%s'", m.searchQuery)))
		}
		s.WriteString("\n")
	} else {
		// Show results with type, category, and status
		for i, item := range m.filteredItems {
			cursor := "  "
			if m.cursor == i {
				cursor = "▶ "
			}

			statusIcon := m.getStatusIcon(item.Status)
			typeStyle := ui.GetTypeStyle(string(item.Type))

			// Type emoji
			typeEmoji := map[models.ItemType]string{
				models.TypeGame:   "🎮",
				models.TypeAnime:  "🎌",
				models.TypeBook:   "📚",
				models.TypeMovie:  "🎬",
				models.TypeSeries: "📺",
				models.TypeManga:  "📖",
			}

			emoji := typeEmoji[item.Type]

			line := fmt.Sprintf("%s%s %s %-35s %s %s",
				cursor,
				statusIcon,
				emoji,
				typeStyle.Render(item.Title),
				ui.MutedStyle.Render("📂 "+item.CategoryName),
				ui.MutedStyle.Render("["+string(item.Type)+"]"))

			if m.cursor == i {
				s.WriteString(ui.BoldStyle.Render(line))
			} else {
				s.WriteString(line)
			}
			s.WriteString("\n")
		}
	}

	s.WriteString("\n")
	s.WriteString(ui.Separator("─", 80))
	s.WriteString("\n\n")

	s.WriteString(ui.MutedStyle.Render("💡 Type to search │ Enter=View details │ ESC=Back to dashboard"))
	s.WriteString("\n")
	s.WriteString(ui.MutedStyle.Render("   Searches in: Title, Category, Type"))
	s.WriteString("\n")

	return s.String()
}

var uiCmd = &cobra.Command{
	Use:     "ui",
	Aliases: []string{"interactive", "i", "tui"},
	Short:   "Launch interactive UI mode",
	Long: `Launch an interactive terminal UI for browsing and managing your content.

Features:
  • Dashboard with overview of all content types
  • Browse anime, games, books, movies, series, and manga
  • View detailed progress history
  • Add new progress entries
  • Change item statuses
  • Delete items with confirmation
  • Beautiful colors and Nerd Font icons

Navigation:
  ↑↓ or j/k  - Navigate lists
  Enter       - Select/Confirm
  ESC or q    - Go back
  1-8         - Quick jump (dashboard)
  N           - New item (from dashboard or list)
  C           - Create category (from dashboard or categories)
  A           - Add progress (from list)
  S           - Change status (from list)
  D           - Delete (from list)
  E           - Edit item (from list or detail)
  Ctrl+S      - Save changes (edit/new item/category screen)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		p := tea.NewProgram(initialModel(), tea.WithAltScreen())
		_, err := p.Run()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		return nil
	},
}

func init() {
	// This will be registered in root.go
}
