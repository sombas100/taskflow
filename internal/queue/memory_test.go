package queue

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"taskflow/internal/job"
)

func createTestQueue(t *testing.T, capacity int) *MemeoryQueue {
	t.Helper()

	q, err := NewMemoryQueue(capacity)

	if err != nil {
		t.Fatalf("failed to create queue: %v", err)
	}

	return q
}

func createTestJob(t *testing.T, id string) *job.Job {
	t.Helper()

	j, err := job.NewJob(
		id,
		"send_email",
		[]byte(`{}`),
		3,
	)

	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	return j
}

func TestMemoryQueueFIFO(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Second,
	)
	defer cancel()

	q := createTestQueue(t, 3)

	for i := 1; i <= 3; i++ {
		j := createTestJob(
			t,
			fmt.Sprintf("job-%03d", i),
		)

		if err := q.Enqueue(ctx, j); err != nil {
			t.Fatalf("failed to enqueue job: %v", err)
		}
	}

	for i := 1; i <= 3; i++ {
		j, err := q.Dequeue(ctx)

		if err != nil {
			t.Fatalf("failed to dequeue job: %v", err)
		}

		expectedID := fmt.Sprintf("job-%03d", i)

		if j.ID != expectedID {
			t.Errorf(
				"expected %s, got %s",
				expectedID,
				j.ID,
			)
		}
	}

	if q.Len() != 0 {
		t.Errorf("expected empty queue, got %d jobs", q.Len())
	}
}

func TestMemoryQueueFull(t *testing.T) {
	q := createTestQueue(t, 1)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Second,
	)
	defer cancel()

	firstJob := createTestJob(t, "job-001")

	if err := q.Enqueue(ctx, firstJob); err != nil {
		t.Fatalf("failed to enqueue first job: %v", err)
	}

	secondJob := createTestJob(t, "job-002")

	timeoutCtx, timeoutCancel := context.WithTimeout(
		ctx,
		50*time.Millisecond,
	)
	defer timeoutCancel()

	err := q.Enqueue(timeoutCtx, secondJob)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected deadline exceeded, got %v", err)
	}

	if q.Len() != 1 {
		t.Errorf("expected 1 job, got %d", q.Len())
	}
}

func TestMemoryQueueEmpty(t *testing.T) {
	q := createTestQueue(t, 1)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()

	j, err := q.Dequeue(ctx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected deadline exceeded, got %v", err)
	}

	if j != nil {
		t.Error("expected nil job")
	}
}

func TestMemoryQueueInvalidCapacity(t *testing.T) {
	q, err := NewMemoryQueue(0)

	if !errors.Is(err, ErrInvalidCapacity) {
		t.Errorf("expected invalid capacity error, got %v", err)
	}

	if q != nil {
		t.Error("expected nil queue")
	}
}

func TestMemoryQueueNilJob(t *testing.T) {
	q := createTestQueue(t, 1)

	err := q.Enqueue(context.Background(), nil)

	if !errors.Is(err, ErrNilJob) {
		t.Errorf("expected nil job error, got %v", err)
	}
}
