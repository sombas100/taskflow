package job

import "errors"

var (
	ErrInvalidID          = errors.New("job ID cannot be empty")
	ErrInvalidType        = errors.New("job type cannot be empty")
	ErrInvalidMaxAttempts = errors.New("max attempts must be greater than zero")
	ErrInvalidPayload     = errors.New("job payload must contain valid JSON")
	ErrInvalidTransition  = errors.New("invalid job state transition")
	ErrMaxAttemptsReached = errors.New("maximum job attempts reached")
)
