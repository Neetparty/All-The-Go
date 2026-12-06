package errorstatus

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct{}
type Output struct {
	Status int    `json:"status"`
	Error  string `json:"error"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the domain errors at the http boundary exercise.
//
// TODO: Turn fixture error kinds into wrapped domain errors, then map them via
// errors.Is. Unknown errors must produce a generic JSON error. Do not leak the wrapped
// message in a 500 response.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
