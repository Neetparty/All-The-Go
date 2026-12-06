package configdefaults

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type (
	Input  struct{}
	Output struct {
		Port      int   `json:"port"`
		TimeoutMS int64 `json:"timeout_ms"`
	}
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the configuration defaults exercise.
//
// TODO: Read PORT and REQUEST_TIMEOUT from an injected environment lookup, defaulting to
// 8080 and 2s. Name the invalid setting in errors. Output timeout values in
// milliseconds.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	env, err := s.repo.LoadEnv()
	if err != nil {
		return Output{}, err
	}
	return env, nil
}
