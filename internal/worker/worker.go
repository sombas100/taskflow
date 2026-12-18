package worker

import (
	"context"
	"fmt"

	"taskflow/internal/handler"
	"taskflow/internal/job"
	"taskflow/internal/queue"
)

type Worker struct {
	id       int
	queue    *queue.MemoryQueue
	registry *handler.Registry
}

func NewWorker(id int, q *queue.MemoryQueue, registry *handler.Registry) *Worker {
	return &Worker{
		id:       id,
		queue:    q,
		registry: registry,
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

		w.processJob(ctx, j)
	}
}

func (w *Worker) processJob(
	ctx context.Context,
	j *job.Job,
) {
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

	h, exists := w.registry.Get(j.Type)

	if !exists {
		w.failJob(j, "unknown job type: "+j.Type)
		return
	}

	if err := h(ctx, j.Payload); err != nil {
		w.failJob(j, err.Error())
		return
	}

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

func (w *Worker) failJob(j *job.Job, reason string) {
	if err := j.Fail(reason); err != nil {
		fmt.Printf(
			"Worker %d could not mark job %s as failed: %v\n",
			w.id, j.ID, err,
		)
		return
	}

	fmt.Printf(
		"Worker %d failed job %s: %s\n",
		w.id, j.ID, reason,
	)
}
