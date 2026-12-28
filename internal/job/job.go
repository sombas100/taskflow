package job

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

type Job struct {
	ID          string
	Type        string
	Payload     []byte
	Status      Status
	Attempts    int
	MaxAttempts int
	Error       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func updateTimestamp(j *Job) {
	j.UpdatedAt = time.Now().UTC()
}

func NewJob(
	id string,
	jobType string,
	payload []byte,
	maxAttempts int,
) (*Job, error) {
	id = strings.TrimSpace(id)
	jobType = strings.TrimSpace(jobType)

	if id == "" {
		return nil, ErrInvalidID
	}

	if jobType == "" {
		return nil, ErrInvalidType
	}

	if maxAttempts <= 0 {
		return nil, ErrInvalidMaxAttempts
	}

	if !json.Valid(payload) {
		return nil, ErrInvalidPayload
	}

	now := time.Now().UTC()

	return &Job{
		ID:          id,
		Type:        jobType,
		Payload:     bytes.Clone(payload),
		Status:      StatusPending,
		Attempts:    0,
		MaxAttempts: maxAttempts,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (j *Job) Start() error {
	if j.Status != StatusPending {
		return fmt.Errorf(
			"%w: cannot start job with status %s",
			ErrInvalidTransition,
			j.Status,
		)
	}

	if j.Attempts >= j.MaxAttempts {
		return ErrMaxAttemptsReached
	}

	j.Status = StatusRunning
	j.Attempts++
	updateTimestamp(j)

	return nil
}

func (j *Job) Complete() error {
	if j.Status != StatusRunning {
		return fmt.Errorf(
			"%w: cannot complete job with status: %s",
			ErrInvalidTransition,
			j.Status,
		)
	}

	j.Status = StatusCompleted
	j.Error = ""
	updateTimestamp(j)
	return nil
}

func (j *Job) Fail(reason string) error {
	if j.Status != StatusRunning {
		return fmt.Errorf(
			"%w: cannot fail job with status: %s",
			ErrInvalidTransition,
			j.Status,
		)
	}

	j.Status = StatusFailed
	j.Error = reason
	updateTimestamp(j)
	return nil
}

func (j *Job) Cancel() error {
	if j.Status != StatusPending {
		return fmt.Errorf(
			"%w: cannot cancel job with status: %s",
			ErrInvalidTransition,
			j.Status,
		)
	}

	j.Status = StatusCancelled
	updateTimestamp(j)
	return nil
}

func (j *Job) Retry(reason string) error {
	if j.Status != StatusRunning {
		return fmt.Errorf(
			"%w: cannot retry job with status %s",
			ErrInvalidTransition,
			j.Status,
		)
	}

	if j.Attempts >= j.MaxAttempts {
		return ErrMaxAttemptsReached
	}

	j.Status = StatusPending
	j.Error = reason
	updateTimestamp(j)

	return nil
}
