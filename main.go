package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/zeo-assignment/durable-engine/engine"
	"github.com/zeo-assignment/durable-engine/examples/onboarding"
)

type WorkflowState struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"` // PENDING, RUNNING, COMPLETED, FAILED
}

var (
	workflows = make(map[string]*WorkflowState)
	mu        sync.RWMutex
)

func main() {
	// Clean DB on start for this demo (optional)
	// os.Remove("workflow.db")
	// os.Remove("workflow.db-wal")
	// os.Remove("workflow.db-shm")

	// Verify static directory exists
	if _, err := os.Stat("static"); os.IsNotExist(err) {
		log.Fatal("static directory not found. Please create it and add index.html")
	}

	http.Handle("/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/api/workflow", triggerWorkflowHandler)
	http.HandleFunc("/api/workflows", listWorkflowsHandler)

	port := "8080"
	fmt.Printf("Server starting on http://localhost:%s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func triggerWorkflowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	wfID := fmt.Sprintf("wf-%d", time.Now().Unix())

	mu.Lock()
	workflows[wfID] = &WorkflowState{
		ID:     wfID,
		Name:   req.Name,
		Status: "RUNNING",
	}
	mu.Unlock()

	go runWorkflow(wfID, req.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": wfID, "status": "STARTED"})
}

func listWorkflowsHandler(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	list := make([]*WorkflowState, 0, len(workflows))
	for _, wf := range workflows {
		list = append(list, wf)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func runWorkflow(wfID, employeeName string) {
	dbPath := "workflow.db"
	ctx := context.Background()
	durableCtx, err := engine.NewContext(ctx, wfID, dbPath)
	if err != nil {
		log.Printf("Failed to init engine for %s: %v", wfID, err)
		updateStatus(wfID, "FAILED")
		return
	}
	defer durableCtx.Close()

	emp := onboarding.Employee{
		Name:  employeeName,
		Email: fmt.Sprintf("%s@example.com", employeeName),
	}

	fmt.Printf("=== Running Workflow [%s] ===\n", wfID)
	err = onboarding.RunWorkflow(durableCtx, emp)
	if err != nil {
		log.Printf("Workflow %s failed: %v", wfID, err)
		updateStatus(wfID, "FAILED")
	} else {
		fmt.Printf("=== Workflow %s Finished Successfully ===\n", wfID)
		updateStatus(wfID, "COMPLETED")
	}
}

func updateStatus(wfID, status string) {
	mu.Lock()
	defer mu.Unlock()
	if wf, ok := workflows[wfID]; ok {
		wf.Status = status
	}
}
