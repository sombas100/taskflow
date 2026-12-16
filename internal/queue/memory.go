package queue

import (
	"context"
	"errors"

	"taskflow/internal/job"
)

var (
	ErrInvalidCapacity = errors.New("queue capacity must be greater than zero")
	ErrNilJob          = errors.New("cannot enqueue a nil job")
)

type MemoryQueue struct {
	jobs chan *job.Job
}

func NewMemoryQueue(capacity int) (*MemoryQueue, error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}

	return &MemoryQueue{
		jobs: make(chan *job.Job, capacity),
	}, nil
}

func (q *MemoryQueue) Enqueue(
	ctx context.Context,
	j *job.Job,
) error {
	if j == nil {
		return ErrNilJob
	}

	select {
	case q.jobs <- j:
		return nil

	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *MemoryQueue) Dequeue(
	ctx context.Context,
) (*job.Job, error) {
	select {
	case j := <-q.jobs:
		return j, nil

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (q *MemoryQueue) Len() int {
	return len(q.jobs)
}

func (q *MemoryQueue) Capacity() int {
	return cap(q.jobs)
}
