package engine

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// Step executes a durable step.
// If id is empty, an automatic ID is generated.
func Step[T any](ctx *DurableContext, id string, fn func() (T, error)) (T, error) {
	var result T

	// Automatic ID generation if not provided
	if id == "" {
		id = ctx.NextSequenceID()
	}
	stepKey := id // In a real system, might combine with parent ID for nesting

	// 1. Check if step already exists
	var outputBlob []byte
	var errorStr string
	var status string

	err := ctx.db.QueryRow(`
		SELECT output, error, status FROM steps 
		WHERE workflow_id = ? AND step_id = ?
	`, ctx.WorkflowID, stepKey).Scan(&outputBlob, &errorStr, &status)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, fmt.Errorf("failed to query step %s: %w", stepKey, err)
	}

	// 2. If exists and completed/failed, return cached result
	if err == nil {
		fmt.Printf("[ENGINE] Resuming Step '%s' (Status: %s)\n", stepKey, status)
		if status == "COMPLETED" {
			if len(outputBlob) > 0 {
				if err := json.Unmarshal(outputBlob, &result); err != nil {
					return result, fmt.Errorf("failed to unmarshal output for step %s: %w", stepKey, err)
				}
			}
			return result, nil
		} else if status == "FAILED" {
			return result, errors.New(errorStr)
		}
		// If PENDING (zombie), we re-execute (at-least-once)
	} else {
		fmt.Printf("[ENGINE] Executing Step '%s'\n", stepKey)
	}

	// 3. Mark as PENDING (Optional optimization, but good for visibility)
	_, err = ctx.db.Exec(`
		INSERT INTO steps (workflow_id, step_id, status) VALUES (?, ?, 'PENDING')
		ON CONFLICT(workflow_id, step_id) DO UPDATE SET status = 'PENDING'
	`, ctx.WorkflowID, stepKey)
	if err != nil {
		return result, fmt.Errorf("failed to record pending state for step %s: %w", stepKey, err)
	}

	// 4. Execute function
	result, fnErr := fn()

	// 5. Save result
	status = "COMPLETED"
	var blob []byte
	errorString := ""

	if fnErr != nil {
		status = "FAILED"
		errorString = fnErr.Error()
	} else {
		blob, err = json.Marshal(result)
		if err != nil {
			return result, fmt.Errorf("failed to marshal result for step %s: %w", stepKey, err)
		}
	}

	_, err = ctx.db.Exec(`
		UPDATE steps SET output = ?, error = ?, status = ? 
		WHERE workflow_id = ? AND step_id = ?
	`, blob, errorString, status, ctx.WorkflowID, stepKey)
	if err != nil {
		return result, fmt.Errorf("failed to save step result %s: %w", stepKey, err)
	}

	return result, fnErr
}
