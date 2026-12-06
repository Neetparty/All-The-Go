package webhooksig

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Timestamp int64  `json:"timestamp"`
	Body      string `json:"body"`
	Signature string `json:"signature"`
}
type Output struct {
	Status int `json:"status"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the webhook signature validation exercise.
//
// TODO: Verify hex HMAC-SHA256 over the literal timestamp, dot, and raw body. Enforce
// the allowed time skew using the fixture clock. Return 204 on acceptance or 401 on
// rejection.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
