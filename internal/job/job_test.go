package job

import (
	"errors"
	"testing"
)

func createTestJob(t *testing.T) *Job {
	t.Helper()

	j, err := NewJob(
		"job-001",
		"send_email",
		[]byte(`{}`),
		3,
	)

	if err != nil {
		t.Fatalf("failed to create test job: %v", err)
	}

	return j
}

func TestNewJob(t *testing.T) {
	j := createTestJob(t)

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

func TestJobFail(t *testing.T) {
	j := createTestJob(t)

	if err := j.Start(); err != nil {
		t.Fatalf("failed to start job: %v", err)
	}

	reason := "database connection timeout"

	if err := j.Fail(reason); err != nil {
		t.Fatalf("failed to mark job as failed: %v", err)
	}

	if j.Status != StatusFailed {
		t.Errorf("expected failed status, got %s", j.Status)
	}

	if j.Error != reason {
		t.Errorf("expected error %q, got %q", reason, j.Error)
	}

	if j.Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", j.Attempts)
	}
}

func TestJobCancel(t *testing.T) {
	j := createTestJob(t)

	if err := j.Cancel(); err != nil {
		t.Fatalf("failed to cancel job: %v", err)
	}

	if j.Status != StatusCancelled {
		t.Errorf("expected cancelled status, got: %s", j.Status)
	}

	if j.Attempts != 0 {
		t.Errorf("expected 0 attempts, got: %d", j.Attempts)
	}
}

func TestJobMaxAttempts(t *testing.T) {
	j := createTestJob(t)

	j.Attempts = j.MaxAttempts

	err := j.Start()

	if !errors.Is(err, ErrMaxAttemptsReached) {
		t.Errorf("expected max attempts error, got %v", err)
	}

	if j.Status != StatusPending {
		t.Errorf("expected pending status, got %s", j.Status)
	}

	if j.Attempts != j.MaxAttempts {
		t.Error("attempt count should remain unchanged")
	}
}

func TestJobInvalidTransitions(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		action func(*Job) error
	}{
		{
			name:   "start running job",
			status: StatusRunning,
			action: (*Job).Start,
		},
		{
			name:   "start completed job",
			status: StatusCompleted,
			action: (*Job).Start,
		},
		{
			name:   "fail pending job",
			status: StatusPending,
			action: func(j *Job) error {
				return j.Fail("test failure")
			},
		},
		{
			name:   "cancel running job",
			status: StatusRunning,
			action: (*Job).Cancel,
		},
		{
			name:   "start cancelled job",
			status: StatusCancelled,
			action: (*Job).Start,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := createTestJob(t)
			j.Status = tt.status

			err := tt.action(j)

			if !errors.Is(err, ErrInvalidTransition) {
				t.Errorf(
					"expected invalid transition error, got %v",
					err,
				)
			}

			if j.Status != tt.status {
				t.Errorf(
					"expected status %s to remain unchanged, got %s",
					tt.status,
					j.Status,
				)
			}
		})
	}
}

func TestJobRetry(t *testing.T) {
	j := createTestJob(t)

	if err := j.Start(); err != nil {
		t.Fatalf("failed to start job: %v", err)
	}

	if err := j.Retry("network timeout"); err != nil {
		t.Fatalf("failed to retry job: %v", err)
	}

	if j.Status != StatusPending {
		t.Errorf("expected pending status, got %s", j.Status)
	}

	if j.Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", j.Attempts)
	}

	if j.Error != "network timeout" {
		t.Errorf("unexpected job error: %s", j.Error)
	}
}

func TestJobRetryMaxAttempts(t *testing.T) {
	j := createTestJob(t)
	j.MaxAttempts = 1

	if err := j.Start(); err != nil {
		t.Fatalf("failed to start job: %v", err)
	}

	err := j.Retry("network timeout")

	if !errors.Is(err, ErrMaxAttemptsReached) {
		t.Errorf("expected max attempts error, got %v", err)
	}

	if j.Status != StatusRunning {
		t.Errorf("expected running status, got %s", j.Status)
	}

	if j.Attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", j.Attempts)
	}
}

func TestJobRetryInvalidTransition(t *testing.T) {
	j := createTestJob(t)

	err := j.Retry("network timeout")

	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected invalid transition, got %v", err)
	}

	if j.Status != StatusPending {
		t.Errorf("expected pending status, got %s", j.Status)
	}

	if j.Attempts != 0 {
		t.Errorf("expected 0 attempts, got %d", j.Attempts)
	}
}
