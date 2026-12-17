package worker

import (
	"context"
	"fmt"
	"time"

	"taskflow/internal/job"
	"taskflow/internal/queue"
)

type Worker struct {
	id    int
	queue *queue.MemoryQueue
}

func NewWorker(id int, q *queue.MemoryQueue) *Worker {
	return &Worker{
		id:    id,
		queue: q,
	}
}

func (w *Worker) Run(ctx context.Context) {
	fmt.Printf("Worker %d started\n", w.id)

	for {
		j, err := w.queue.Dequeue(ctx)

		if err != nil {
			fmt.Printf(
				"Worker %d stopped: %v\n",
				w.id,
				err,
			)

			return
		}

		w.processJob(j)
	}
}

func (w *Worker) processJob(j *job.Job) {
	if err := j.Start(); err != nil {
		fmt.Printf(
			"Worker %d could not start job %s: %v\n",
			w.id,
			j.ID,
			err,
		)
		return
	}

	fmt.Printf(
		"Worker %d processing: %s | Status: %s | Attempt: %d\n",
		w.id,
		j.ID,
		j.Status,
		j.Attempts,
	)

	time.Sleep(500 * time.Millisecond)

	if err := j.Complete(); err != nil {
		fmt.Printf(
			"Worker %d could not complete job %s: %v\n",
			w.id,
			j.ID,
			err,
		)
		return
	}

	fmt.Printf(
		"Worker %d finished: %s | Status: %s\n",
		w.id,
		j.ID,
		j.Status,
	)
}
