package dashboard

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	DeadlineMS int64 `json:"deadline_ms"`
}
type Output struct {
	Status               int      `json:"status"`
	Profile              string   `json:"profile"`
	Orders               int      `json:"orders"`
	OrdersError          string   `json:"orders_error"`
	Recommendations      []string `json:"recommendations"`
	RecommendationsError string   `json:"recommendations_error"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the concurrent dashboard aggregation exercise.
//
// TODO: Call the three fake upstreams concurrently under one deadline. Profile is
// required; any profile failure maps to 502. Decode the optional order count and
// recommendation IDs independently. A timed-out optional source reports "timeout"
// in its own error field while leaving the other results available in a 200 response.
// Use local httptest handlers.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
