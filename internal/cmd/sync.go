package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	tea "github.com/charmbracelet/bubbletea"
	"limitless-cli/internal/api"
	"limitless-cli/internal/config"
	"limitless-cli/internal/db"
	"limitless-cli/internal/ui"
)

var (
	syncSince string
	syncFull  bool
	syncWipe  bool
	syncQuiet bool
)

var SyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Fetch new lifelogs from Limitless API and update local DB",
	Long: `Sync command fetches new lifelogs from the Limitless API and updates
the local database and vector index.

Examples:
  limitless sync                           # Sync new entries since last sync
  limitless sync --since "2025-08-01"     # Sync entries since specific date
  limitless sync --full                   # Full re-sync
  limitless sync --wipe                   # Wipe and rebuild everything`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSync()
	},
}

func init() {
	SyncCmd.Flags().StringVar(&syncSince, "since", "", "Only pull entries newer than this date (YYYY-MM-DD)")
	SyncCmd.Flags().BoolVar(&syncFull, "full", false, "Full re-index")
	SyncCmd.Flags().BoolVar(&syncWipe, "wipe", false, "Drop and rebuild index")
	SyncCmd.Flags().BoolVar(&syncQuiet, "quiet", false, "Run without interactive UI")
}

type syncModel struct {
	progress  float64
	status    string
	complete  bool
	err       error
	processed int
	total     int
}

type syncProgressMsg struct {
	processed int
	total     int
	status    string
}

type syncCompleteMsg struct {
	err error
}

func (m syncModel) Init() tea.Cmd {
	return performSync
}

func (m syncModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case syncProgressMsg:
		m.processed = msg.processed
		m.total = msg.total
		m.status = msg.status
		if m.total > 0 {
			m.progress = float64(m.processed) / float64(m.total)
		}
		return m, nil
	case syncCompleteMsg:
		m.complete = true
		m.err = msg.err
		return m, tea.Quit
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m syncModel) View() string {
	if m.complete {
		if m.err != nil {
			return fmt.Sprintf("❌ Sync failed: %v\n", m.err)
		}
		return fmt.Sprintf("✅ Sync complete! Processed %d lifelogs.\n", m.processed)
	}

	if m.total > 0 {
		progressBar := ui.ProgressBar(m.progress, 40)
		return fmt.Sprintf("🔄 Syncing lifelogs...\n\n%s %d/%d\n\n%s\n\nPress Ctrl+C to cancel",
			progressBar, m.processed, m.total, m.status)
	}

	return fmt.Sprintf("🔄 %s\n\nPress Ctrl+C to cancel", m.status)
}

func performSync() tea.Msg {
	cfg := config.Get()

	// Open database
	database, err := db.New(cfg.DBPath)
	if err != nil {
		return syncCompleteMsg{err: fmt.Errorf("failed to open database: %w", err)}
	}
	defer database.Close()

	// Create API client
	client := api.NewClient()

	// Determine sync start date
	var since *time.Time
	if syncSince != "" {
		t, err := time.Parse("2006-01-02", syncSince)
		if err != nil {
			return syncCompleteMsg{err: fmt.Errorf("invalid date format: %w", err)}
		}
		since = &t
	} else if !syncFull && !syncWipe {
		// Get last sync timestamp
		lastSyncStr, err := database.GetSyncStatus("last_sync")
		if err == nil && lastSyncStr != "" {
			t, err := time.Parse(time.RFC3339, lastSyncStr)
			if err == nil {
				since = &t
			}
		}
	}

	processed := 0
	cursor := ""
	limit := 100

	for {
		// Fetch lifelogs
		lifelogs, nextCursor, hasMore, err := client.GetLifelogsConverted(since, cursor, limit)
		if err != nil {
			return syncCompleteMsg{err: fmt.Errorf("failed to fetch lifelogs: %w", err)}
		}

		// Process batch
		for _, lifelog := range lifelogs {
			if err := database.InsertLifelog(&lifelog); err != nil {
				return syncCompleteMsg{err: fmt.Errorf("failed to insert lifelog %s: %w", lifelog.ID, err)}
			}
			processed++
		}

		if !hasMore {
			break
		}
		cursor = nextCursor
	}

	// Update last sync timestamp
	if err := database.SetSyncStatus("last_sync", time.Now().Format(time.RFC3339)); err != nil {
		return syncCompleteMsg{err: fmt.Errorf("failed to update sync status: %w", err)}
	}

	return syncCompleteMsg{err: nil}
}

func runSync() error {
	if syncQuiet {
		return runSyncQuiet()
	}

	model := syncModel{
		status: "Initializing sync...",
	}

	program := tea.NewProgram(model)
	_, err := program.Run()
	return err
}

func runSyncQuiet() error {
	fmt.Println("🔄 Starting sync...")

	cfg := config.Get()

	// Open database
	database, err := db.New(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer database.Close()

	// Create API client
	client := api.NewClient()

	// Determine sync start date
	var since *time.Time
	if syncSince != "" {
		t, err := time.Parse("2006-01-02", syncSince)
		if err != nil {
			return fmt.Errorf("invalid date format: %w", err)
		}
		since = &t
	} else if !syncFull && !syncWipe {
		// Get last sync timestamp
		lastSyncStr, err := database.GetSyncStatus("last_sync")
		if err == nil && lastSyncStr != "" {
			t, err := time.Parse(time.RFC3339, lastSyncStr)
			if err == nil {
				since = &t
			}
		}
	}

	processed := 0
	cursor := ""
	limit := 100

	for {
		fmt.Printf("📥 Fetching lifelogs (batch %d)...\n", processed/limit+1)

		// Fetch lifelogs
		lifelogs, nextCursor, hasMore, err := client.GetLifelogsConverted(since, cursor, limit)
		if err != nil {
			return fmt.Errorf("failed to fetch lifelogs: %w", err)
		}

		// Process batch
		for _, lifelog := range lifelogs {
			if err := database.InsertLifelog(&lifelog); err != nil {
				return fmt.Errorf("failed to insert lifelog %s: %w", lifelog.ID, err)
			}
			processed++
		}

		fmt.Printf("💾 Processed %d lifelogs\n", processed)

		if !hasMore {
			break
		}
		cursor = nextCursor
	}

	// Update last sync timestamp
	if err := database.SetSyncStatus("last_sync", time.Now().Format(time.RFC3339)); err != nil {
		return fmt.Errorf("failed to update sync status: %w", err)
	}

	fmt.Printf("✅ Sync complete! Processed %d lifelogs.\n", processed)
	return nil
}
