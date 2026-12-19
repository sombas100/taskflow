package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"taskflow/internal/handler"
	"taskflow/internal/job"
	"taskflow/internal/queue"
	"taskflow/internal/worker"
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

	registry := handler.NewRegistry()
	if err := registry.Register(
		"send_email",
		handler.SendEmail,
	); err != nil {
		log.Fatal(err)
	}
	if err := registry.Register(
		"generate_report",
		handler.GenerateReport,
	); err != nil {
		log.Fatal(err)
	}

	pool, err := worker.NewWorkerPool(3, q, registry)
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

		pool.Run(ctx)
	}()

	wg.Wait()

	fmt.Println("All goroutines finished")
	fmt.Println("Remaining jobs:", q.Len())
}

func produceJobs(
	ctx context.Context,
	q *queue.MemoryQueue,
) {
	for i := 1; i <= 6; i++ {
		var jobType string
		var payload []byte

		if i%2 == 0 {
			jobType = "generate_report"

			payload = []byte(`{
				"name": "monthly_sales",
				"format": "pdf"
			}`)
		} else {
			jobType = "send_email"

			payload = []byte(`{
				"to": "user@example.com",
				"subject": "Welcome to Taskflow"
			}`)
		}

		j, err := job.NewJob(
			fmt.Sprintf("job-%03d", i),
			jobType,
			payload,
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

		fmt.Printf(
			"Produced: %s | Type: %s\n",
			j.ID,
			j.Type,
		)
	}
}
