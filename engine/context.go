package engine

import (
	"context"
	"database/sql"
	"fmt"
	"sync/atomic"

	_ "modernc.org/sqlite" // Pure Go SQLite driver
)

// DurableContext extends standard context with durability features
type DurableContext struct {
	context.Context
	WorkflowID string
	db         *sql.DB
	Counter    int64 // Local sequence counter for automatic IDs
}

// NewContext creates a new DurableContext
func NewContext(ctx context.Context, workflowID string, dbPath string) (*DurableContext, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	// Create table if not exists with WAL mode for concurrency
	_, err = db.Exec(`
		PRAGMA journal_mode=WAL;
		CREATE TABLE IF NOT EXISTS steps (
			workflow_id TEXT,
			step_id TEXT,
			output BLOB,
			error TEXT,
			status TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (workflow_id, step_id)
		);
	`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to init db: %w", err)
	}

	return &DurableContext{
		Context:    ctx,
		WorkflowID: workflowID,
		db:         db,
		Counter:    0,
	}, nil
}

// Close closes the database connection
func (dc *DurableContext) Close() error {
	return dc.db.Close()
}

// NextSequenceID generates a sequential ID for steps
func (dc *DurableContext) NextSequenceID() string {
	val := atomic.AddInt64(&dc.Counter, 1)
	return fmt.Sprintf("%d", val)
}
