package worker

import (
	"context"
	"errors"
	"sync"
	"taskflow/internal/queue"
)

var ErrInvalidWorkerCount = errors.New(
	"worker count must be greater than zero",
)

type WorkerPool struct {
	workers []*Worker
}

func NewWorkerPool(
	count int,
	q *queue.MemoryQueue,
) (*WorkerPool, error) {
	if count <= 0 {
		return nil, ErrInvalidWorkerCount
	}

	workers := make([]*Worker, 0, count)

	for i := 1; i <= count; i++ {
		workers = append(workers, NewWorker(i, q))
	}

	return &WorkerPool{
		workers: workers,
	}, nil
}

func (p *WorkerPool) Run(ctx context.Context) {
	var wg sync.WaitGroup

	wg.Add(len(p.workers))

	for _, w := range p.workers {
		go func() {
			defer wg.Done()

			w.Run(ctx)
		}()
	}

	wg.Wait()
}
