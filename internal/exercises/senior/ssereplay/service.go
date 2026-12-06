package ssereplay

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	LastEventID string `json:"last_event_id"`
}
type Output struct {
	Status int     `json:"status"`
	Events []Event `json:"events"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the sse replay and live continuation exercise.
//
// TODO: Parse Last-Event-ID, replay buffered events after that ID, then send live events
// in order. Return 409 before writing any events if needed history has been evicted.
// Unsubscribe when the request is canceled.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
