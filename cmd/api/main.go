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

	extraJob, err := job.NewJob(
		"job-004",
		"send_email",
		[]byte(`{}`),
		3,
	)

	if err != nil {
		log.Fatal(err)
	}

	enqueueCtx, enqueueCancel := context.WithTimeout(
		ctx,
		2*time.Second,
	)

	defer enqueueCancel()

	fmt.Println("Attempting to enqueue into full queue...")

	err = q.Enqueue(enqueueCtx, extraJob)

	if err != nil {
		fmt.Println("Expected enqueue error:", err)
	}

	fmt.Println("Queue size:", q.Len())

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
