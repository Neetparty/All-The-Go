package clientlimit

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Request struct {
	Client string `json:"client"`
	AtMS   int64  `json:"at_ms"`
}
type Input struct {
	Requests []Request `json:"requests"`
}
type Output struct {
	Statuses []int `json:"statuses"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the per-client token bucket exercise.
//
// TODO: Give each client a separate bucket and refill to the configured capacity. Drive
// time using the fixture offsets. Report 200 for allowed requests and 429 for denied
// requests.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
