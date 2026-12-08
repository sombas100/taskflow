package job

import (
	"errors"
	"testing"
)

func TestNewJob(t *testing.T) {
	payload := []byte(`{"to":"user@example.com"}`)

	j, err := NewJob(
		"job-001",
		"send_email",
		payload,
		3,
	)

	if err != nil {
		t.Fatalf("expected no error, received: %v", err)
	}

	if j.Status != StatusPending {
		t.Fatalf("expected status pending, received: %s", j.Status)
	}

	if j.Attempts != 0 {
		t.Fatalf("expected 0 attempts, received: %d", j.Attempts)
	}

	if j.MaxAttempts != 3 {
		t.Fatalf("expected 3 max attempts, received: %d", j.MaxAttempts)
	}

	if j.ID != "job-001" {
		t.Fatalf("expected job-001, received: %s", j.ID)
	}
}

func TestNewJobValidation(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		jobType     string
		payload     []byte
		maxAttempts int
		wantErr     error
	}{
		{
			name:        "empty ID",
			id:          "",
			jobType:     "send_email",
			payload:     []byte(`{}`),
			maxAttempts: 3,
			wantErr:     ErrInvalidID,
		},
		{
			name:        "empty job type",
			id:          "job-001",
			jobType:     "",
			payload:     []byte(`{}`),
			maxAttempts: 3,
			wantErr:     ErrInvalidType,
		},
		{
			name:        "invalid max attempts",
			id:          "job-001",
			jobType:     "send_email",
			payload:     []byte(`{}`),
			maxAttempts: 0,
			wantErr:     ErrInvalidMaxAttempts,
		},
		{
			name:        "invalid JSON payload",
			id:          "job-001",
			jobType:     "send_email",
			payload:     []byte(`invalid json`),
			maxAttempts: 3,
			wantErr:     ErrInvalidPayload,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j, err := NewJob(
				tt.id,
				tt.jobType,
				tt.payload,
				tt.maxAttempts,
			)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}

			if j != nil {
				t.Error("expected nil job when validation fails")
			}
		})
	}
}

func TestJobLifecycle(t *testing.T) {
	j, err := NewJob(
		"job-001",
		"send_email",
		[]byte(`{}`),
		3,
	)

	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	if err := j.Start(); err != nil {
		t.Fatalf("failed to start job: %v", err)
	}

	if j.Status != StatusRunning {
		t.Errorf("expected running, got %s", j.Status)
	}

	if j.Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", j.Attempts)
	}

	if err := j.Complete(); err != nil {
		t.Fatalf("failed to complete job: %v", err)
	}

	if j.Status != StatusCompleted {
		t.Errorf("expected completed, got %s", j.Status)
	}
}

func TestJobInvalidTransition(t *testing.T) {
	j, err := NewJob(
		"job-001",
		"send_email",
		[]byte(`{}`),
		3,
	)

	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	err = j.Complete()

	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected invalid transition error, got %v", err)
	}

	if j.Status != StatusPending {
		t.Errorf("expected pending status, got %s", j.Status)
	}

	if j.Attempts != 0 {
		t.Errorf("expected 0 attempts, got %d", j.Attempts)
	}
}

func TestNewJobPayloadCopy(t *testing.T) {
	payload := []byte(`{"report_id":42}`)

	j, err := NewJob(
		"job-001",
		"generate_report",
		payload,
		3,
	)

	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	payload[0] = 'X'

	if string(j.Payload) != `{"report_id":42}` {
		t.Errorf("job payload was unexpectedly modified: %s", j.Payload)
	}
}
