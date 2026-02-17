package onboarding

import (
	"fmt"
	"time"

	"github.com/zeo-assignment/durable-engine/engine"
	"golang.org/x/sync/errgroup"
)

type Employee struct {
	Name  string
	Email string
}

func RunWorkflow(ctx *engine.DurableContext, emp Employee) error {
	fmt.Printf("Starting workflow for %s\n", emp.Name)

	// Step 1: Create Record (Sequential)
	recordID, err := engine.Step(ctx, "create-record", func() (string, error) {
		fmt.Println("  -> Creating Employee Record...")
		time.Sleep(500 * time.Millisecond) // Simulate work
		return fmt.Sprintf("REC-%s-%d", emp.Name, time.Now().Unix()), nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("  <- Record Created: %s\n", recordID)

	// Step 2 & 3: Provision Laptop & Access (Parallel)
	// We use an errgroup to run these in parallel.
	g, _ := errgroup.WithContext(ctx)

	// Note: For parallel steps, we MUST provide unique IDs or use a deterministic way to generate them.
	// Automatic sequential IDs in parallel blocks are tricky without explicit ordering.
	// We'll use explicit IDs here.

	g.Go(func() error {
		_, err := engine.Step(ctx, "provision-laptop", func() (bool, error) {
			fmt.Println("  -> Provisioning Laptop...")
			time.Sleep(1 * time.Second)
			return true, nil
		})
		return err
	})

	g.Go(func() error {
		_, err := engine.Step(ctx, "provision-access", func() (bool, error) {
			fmt.Println("  -> Provisioning Access...")
			time.Sleep(800 * time.Millisecond)
			return true, nil
		})
		return err
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("parallel provision failed: %w", err)
	}
	fmt.Println("  <- Provisioning Complete")

	// Step 4: Send Welcome Email (Sequential)
	// Demonstrating "Automatic Sequence ID" or just next logical step
	_, err = engine.Step(ctx, "send-email", func() (bool, error) {
		fmt.Println("  -> Sending Welcome Email...")
		time.Sleep(200 * time.Millisecond)
		return true, nil
	})
	if err != nil {
		return err
	}
	fmt.Println("  <- Email Sent. Workflow Complete.")

	return nil
}
