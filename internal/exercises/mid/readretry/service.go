package readretry

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Path            string `json:"path"`
	AlreadyCanceled bool   `json:"already_canceled"`
}
type Output struct {
	Status   int    `json:"status"`
	Attempts int    `json:"attempts"`
	Body     string `json:"body"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the upstream get retries exercise.
//
// TODO: Retry GET only on 503, with at most three attempts including the first call.
// Stop on success, 404, other failures, or cancellation. Keep 404 as a normal result;
// exhaustion, other HTTP failures, and cancellation also return an error. Report the
// most recent response status (zero if no response). A fixture can cancel the context
// after one response; that response counts as an attempt. No sleeps are needed.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
