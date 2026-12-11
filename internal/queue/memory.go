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

type MemeoryQueue struct {
	jobs chan *job.Job
}

func NewMemoryQueue(capacity int) (*MemeoryQueue, error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}

	return &MemeoryQueue{
		jobs: make(chan *job.Job, capacity),
	}, nil
}

func (q *MemeoryQueue) Enqueue(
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

func (q *MemeoryQueue) Dequeue(
	ctx context.Context,
) (*job.Job, error) {
	select {
	case j := <-q.jobs:
		return j, nil

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (q *MemeoryQueue) Len() int {
	return len(q.jobs)
}

func (q *MemeoryQueue) Capacity() int {
	return cap(q.jobs)
}
