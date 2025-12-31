package models

import "time"

// Category represents a category of items (gaming console, book genre, streaming platform, etc.)
type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // "gaming", "reading", "watching", "manga", "anime"
	CreatedAt time.Time `json:"created_at"`
}

// ItemType represents the type of item
type ItemType string

const (
	TypeGame   ItemType = "game"
	TypeBook   ItemType = "book"
	TypeMovie  ItemType = "movie"
	TypeSeries ItemType = "series"
	TypeManga  ItemType = "manga"
	TypeAnime  ItemType = "anime"
)

// ItemStatus represents the current status of an item
type ItemStatus string

const (
	// Universal statuses
	StatusBacklog    ItemStatus = "backlog"
	StatusInProgress ItemStatus = "in-progress"
	StatusCompleted  ItemStatus = "completed"
	StatusAbandoned  ItemStatus = "abandoned"

	// Specific aliases (mapped to universal)
	StatusPlaying  ItemStatus = "playing"  // games -> in-progress
	StatusReading  ItemStatus = "reading"  // books -> in-progress
	StatusWatching ItemStatus = "watching" // movies/series -> in-progress
	StatusToRead   ItemStatus = "to-read"  // books -> backlog
)

// Item represents any trackable item (game, book, movie, series, manga, etc.)
type Item struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	CategoryID string     `json:"category_id"`
	Type       ItemType   `json:"type"`
	Status     ItemStatus `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	// Fields for books
	Author      string `json:"author,omitempty"`
	Pages       int    `json:"pages,omitempty"`
	CurrentPage int    `json:"current_page,omitempty"`
	ISBN        string `json:"isbn,omitempty"`

	// Fields for games
	Platform    string `json:"platform,omitempty"`
	ReleaseYear int    `json:"release_year,omitempty"`

	// Fields for movies/series
	Director  string `json:"director,omitempty"`
	Duration  int    `json:"duration,omitempty"`   // minutes
	Episodes  int    `json:"episodes,omitempty"`   // for series
	CurrentEp int    `json:"current_ep,omitempty"` // for series

	// Fields for manga
	Volumes    int `json:"volumes,omitempty"`
	CurrentVol int `json:"current_vol,omitempty"`
	Chapters   int `json:"chapters,omitempty"`

	// Fields for anime
	Studio string `json:"studio,omitempty"`  // Animation studio
	Season int    `json:"season,omitempty"`  // Season number
	Year   int    `json:"year,omitempty"`    // Year of release
}

// Progress represents a progress entry (like a git commit)
type Progress struct {
	ID        string    `json:"id"`
	ItemID    string    `json:"item_id"` // changed from game_id
	Message   string    `json:"message"`
	Details   string    `json:"details,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ItemWithCategory represents an item with its category information
type ItemWithCategory struct {
	Item
	CategoryName string `json:"category_name"`
}

// Legacy types for backward compatibility and migration

// Console is the old model (kept for migration)
type Console struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Game is the old model (kept for migration)
type Game struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	ConsoleID   string    `json:"console_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ReleaseYear int       `json:"release_year,omitempty"`
	Duration    int       `json:"duration,omitempty"`
}

// GameWithConsole is the old model (kept for migration)
type GameWithConsole struct {
	Game
	ConsoleName string `json:"console_name"`
}

// Helper functions

// NormalizeStatus converts alias statuses to universal ones
func NormalizeStatus(status ItemStatus, itemType ItemType) ItemStatus {
	switch status {
	case StatusPlaying, StatusReading, StatusWatching:
		return StatusInProgress
	case StatusToRead:
		return StatusBacklog
	default:
		return status
	}
}

// GetStatusForDisplay returns the appropriate display status based on item type
func GetStatusForDisplay(status ItemStatus, itemType ItemType) ItemStatus {
	if status == StatusInProgress {
		switch itemType {
		case TypeGame:
			return StatusPlaying
		case TypeBook, TypeManga:
			return StatusReading
		case TypeMovie, TypeSeries, TypeAnime:
			return StatusWatching
		}
	}
	return status
}
