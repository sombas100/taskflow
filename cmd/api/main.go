package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"taskflow/internal/job"
	"taskflow/internal/queue"
)

func main() {
	ctx := context.Background()

	q, err := queue.NewMemoryQueue(3)

	if err != nil {
		log.Fatal(err)
	}

	for i := 1; i <= 3; i++ {
		j, err := job.NewJob(
			fmt.Sprintf("job-%03d", i),
			"send_email",
			[]byte(`{"to":"user@example.com"}`),
			3,
		)

		if err != nil {
			log.Fatal(err)
		}

		if err := q.Enqueue(ctx, j); err != nil {
			log.Fatal(err)
		}

		fmt.Println("Enqueued:", j.ID)
	}

	fmt.Printf(
		"\nQueue size: %d/%d\n\n",
		q.Len(),
		q.Capacity(),
	)

	for i := 0; i < 3; i++ {
		j, err := q.Dequeue(ctx)

		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("Dequeued:", j.ID)
	}

	fmt.Println("\nRemaining jobs:", q.Len())

	timeoutCtx, cancel := context.WithTimeout(
		ctx,
		2*time.Second,
	)

	defer cancel()

	fmt.Println("\nAttempting to dequeue from empty queue...")

	_, err = q.Dequeue(timeoutCtx)

	if err != nil {
		fmt.Println("Expected error:", err)
	}
}
