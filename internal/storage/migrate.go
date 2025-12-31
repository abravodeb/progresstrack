package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/abravon/progresstrack/internal/models"
)

// LegacyProgress represents the old Progress structure with game_id
type LegacyProgress struct {
	ID        string    `json:"id"`
	GameID    string    `json:"game_id"` // Old field name
	Message   string    `json:"message"`
	Details   string    `json:"details,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// LegacyData represents the old GameTrack data structure
type LegacyData struct {
	Consoles   []models.Console  `json:"consoles"`
	Games      []models.Game     `json:"games"`
	Progresses []LegacyProgress `json:"progresses"`
}

// MigrateFromGameTrack migrates data from GameTrack to ProgressTrack format
func (s *Store) MigrateFromGameTrack() error {
	legacyFile := filepath.Join(s.dataDir, "data.json")

	// Check if file exists
	if _, err := os.Stat(legacyFile); os.IsNotExist(err) {
		// No legacy data to migrate
		return nil
	}

	// Read legacy data
	fileData, err := os.ReadFile(legacyFile)
	if err != nil {
		return fmt.Errorf("failed to read legacy data: %w", err)
	}

	var legacyData LegacyData
	if err := json.Unmarshal(fileData, &legacyData); err != nil {
		return fmt.Errorf("failed to parse legacy data: %w", err)
	}

	// Check if already migrated (has categories or items)
	var newData Data
	if err := json.Unmarshal(fileData, &newData); err == nil {
		if len(newData.Categories) > 0 || len(newData.Items) > 0 {
			// Already migrated
			return nil
		}
	}

	// Create backup
	backupFile := filepath.Join(s.dataDir, fmt.Sprintf("data.json.backup.%s", time.Now().Format("20060102-150405")))
	if err := os.WriteFile(backupFile, fileData, 0644); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	fmt.Printf("📦 Migrating from GameTrack to ProgressTrack...\n")
	fmt.Printf("🔒 Backup created: %s\n", backupFile)

	// Convert data
	migratedData := Data{
		Categories: make([]models.Category, 0, len(legacyData.Consoles)),
		Items:      make([]models.Item, 0, len(legacyData.Games)),
		Progresses: make([]models.Progress, 0, len(legacyData.Progresses)),
	}

	// Convert consoles to categories
	for _, console := range legacyData.Consoles {
		category := models.Category{
			ID:        console.ID,
			Name:      console.Name,
			Type:      "gaming", // All old consoles become gaming categories
			CreatedAt: console.CreatedAt,
		}
		migratedData.Categories = append(migratedData.Categories, category)
	}

	// Convert games to items
	for _, game := range legacyData.Games {
		item := models.Item{
			ID:         game.ID,
			Title:      game.Title,
			CategoryID: game.ConsoleID,
			Type:       models.TypeGame, // All old games are type "game"
			Status:     models.ItemStatus(game.Status),
			CreatedAt:  game.CreatedAt,
			UpdatedAt:  game.UpdatedAt,
			// Copy game-specific fields
			ReleaseYear: game.ReleaseYear,
		}
		migratedData.Items = append(migratedData.Items, item)
	}

	// Convert progresses (rename game_id to item_id)
	for _, progress := range legacyData.Progresses {
		newProgress := models.Progress{
			ID:        progress.ID,
			ItemID:    progress.GameID, // GameID from old format → ItemID in new format
			Message:   progress.Message,
			Details:   progress.Details,
			CreatedAt: progress.CreatedAt,
		}
		migratedData.Progresses = append(migratedData.Progresses, newProgress)
	}

	// Save migrated data
	if err := s.Save(&migratedData); err != nil {
		return fmt.Errorf("failed to save migrated data: %w", err)
	}

	fmt.Printf("✅ Migration completed successfully!\n")
	fmt.Printf("📊 Migrated:\n")
	fmt.Printf("   - %d categories (from consoles)\n", len(migratedData.Categories))
	fmt.Printf("   - %d items (from games)\n", len(migratedData.Items))
	fmt.Printf("   - %d progress entries\n", len(migratedData.Progresses))
	fmt.Printf("\n💡 You can now use 'ptrack' commands!\n")

	return nil
}

// CheckAndMigrate checks if migration is needed and performs it
func (s *Store) CheckAndMigrate() error {
	dataFile := filepath.Join(s.dataDir, "data.json")

	// If file doesn't exist, no migration needed
	if _, err := os.Stat(dataFile); os.IsNotExist(err) {
		return nil
	}

	// Try to load as new format first
	data, err := s.Load()
	if err != nil {
		// If load fails, might need migration
		return s.MigrateFromGameTrack()
	}

	// Check if it's old format (has consoles/games but no categories/items)
	if len(data.Categories) == 0 && len(data.Items) == 0 {
		// Might be old format, try migration
		return s.MigrateFromGameTrack()
	}

	// Already in new format
	return nil
}
