package handler

import (
	"context"
	"errors"
)

var (
	ErrInvalidType   = errors.New("job type cannot be empty")
	ErrNilHandler    = errors.New("handler cannot be nil")
	ErrHandlerExists = errors.New("handler already registered")
)

type Handler func(ctx context.Context, payload []byte) error

type Registry struct {
	handlers map[string]Handler
}

func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]Handler),
	}
}

func (r *Registry) Register(jobType string, h Handler) error {
	if jobType == "" {
		return ErrInvalidType
	}

	if h == nil {
		return ErrNilHandler
	}

	if _, exists := r.handlers[jobType]; exists {
		return ErrHandlerExists
	}

	r.handlers[jobType] = h
	return nil
}

func (r *Registry) Get(jobType string) (Handler, bool) {
	h, exists := r.handlers[jobType]

	return h, exists
}
