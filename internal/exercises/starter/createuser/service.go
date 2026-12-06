package createuser

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Body string `json:"body"`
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

// Run is the entry point for the strict user json exercise.
//
// TODO: Decode a raw POST /users body. Require non-blank name and email, reject
// malformed JSON, missing values, and unknown keys. Return the status to use at the HTTP
// boundary.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
