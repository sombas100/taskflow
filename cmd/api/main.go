package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"taskflow/internal/job"
	"taskflow/internal/queue"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	q, err := queue.NewMemoryQueue(2)

	if err != nil {
		log.Fatal(err)
	}

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()

		produceJobs(ctx, q)
	}()

	go func() {
		defer wg.Done()

		consumeJobs(ctx, q)
	}()

	wg.Wait()

	fmt.Println("All goroutines finished")
	fmt.Println("Remaining jobs:", q.Len())
}

func produceJobs(
	ctx context.Context,
	q *queue.MemoryQueue,
) {
	for i := 1; i <= 5; i++ {
		j, err := job.NewJob(
			fmt.Sprintf("job-%03d", i),
			"send_email",
			[]byte(`{}`),
			3,
		)

		if err != nil {
			log.Println("Producer error:", err)
			return
		}

		if err := q.Enqueue(ctx, j); err != nil {
			log.Println("Enqueue error:", err)
			return
		}

		fmt.Println("Produced:", j.ID)
	}
}

func consumeJobs(
	ctx context.Context,
	q *queue.MemoryQueue,
) {
	for i := 0; i < 5; i++ {
		j, err := q.Dequeue(ctx)

		if err != nil {
			log.Println("Dequeue error:", err)
			return
		}

		fmt.Println("Consumed:", j.ID)

		time.Sleep(500 * time.Millisecond)
	}
}
