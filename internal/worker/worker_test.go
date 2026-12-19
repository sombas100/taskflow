package worker

import (
	"context"
	"errors"
	"testing"

	"taskflow/internal/handler"
	"taskflow/internal/job"
	"taskflow/internal/queue"
)

func createTestWorker(t *testing.T) (*Worker, *handler.Registry) {
	t.Helper()

	q, err := queue.NewMemoryQueue(1)

	if err != nil {
		t.Fatalf("failed to create queue: %v", err)
	}

	registry := handler.NewRegistry()
	w := NewWorker(1, q, registry)

	return w, registry
}

func createTestJob(t *testing.T, jobType string) *job.Job {
	t.Helper()

	j, err := job.NewJob(
		"job-001",
		jobType,
		[]byte(`{}`),
		3,
	)

	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	return j
}

func TestWorkerProcessJobSuccess(t *testing.T) {
	w, registry := createTestWorker(t)

	executed := false

	h := func(ctx context.Context, payload []byte) error {
		executed = true
		return nil
	}

	if err := registry.Register("test_task", h); err != nil {
		t.Fatalf("failed to register handler: %v", err)
	}

	j := createTestJob(t, "test_task")

	w.processJob(context.Background(), j)

	if !executed {
		t.Error("expected handler to be executed")
	}

	if j.Status != job.StatusCompleted {
		t.Errorf("expected completed status, got %s", j.Status)
	}

	if j.Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", j.Attempts)
	}

	if j.Error != "" {
		t.Errorf("expected empty error, got %s", j.Error)
	}
}

func TestWorkerProcessJobFailure(t *testing.T) {
	w, registry := createTestWorker(t)

	h := func(ctx context.Context, payload []byte) error {
		return errors.New("simulated execution failure")
	}

	if err := registry.Register("test_task", h); err != nil {
		t.Fatalf("failed to register handler: %v", err)
	}

	j := createTestJob(t, "test_task")

	w.processJob(context.Background(), j)

	if j.Status != job.StatusFailed {
		t.Errorf("expected failed status, got %s", j.Status)
	}

	if j.Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", j.Attempts)
	}

	if j.Error != "simulated execution failure" {
		t.Errorf("unexpected job error: %s", j.Error)
	}
}

func TestWorkerUnknownJobType(t *testing.T) {
	w, _ := createTestWorker(t)

	j := createTestJob(t, "unknown_task")

	w.processJob(context.Background(), j)

	if j.Status != job.StatusFailed {
		t.Errorf("expected failed status, got %s", j.Status)
	}

	if j.Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", j.Attempts)
	}

	expectedError := "unknown job type: unknown_task"

	if j.Error != expectedError {
		t.Errorf(
			"expected error %q, got %q",
			expectedError,
			j.Error,
		)
	}
}
