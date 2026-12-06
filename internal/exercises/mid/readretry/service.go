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
// TODO: Retry GET on 503 at most three attempts including the original call. Stop on 404
// or cancellation. Record attempts without sleeping between scripted test responses.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
