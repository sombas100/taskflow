package job

import (
	"bytes"
	"encoding/json"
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
