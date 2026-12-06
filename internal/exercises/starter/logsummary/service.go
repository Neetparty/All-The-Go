package logsummary

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct{}
type Output struct {
	Info    int `json:"info"`
	Warn    int `json:"warn"`
	Error   int `json:"error"`
	Invalid int `json:"invalid"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the streaming log summary exercise.
//
// TODO: Read the fixture through an io.Reader. Count INFO, WARN, ERROR, and malformed
// lines. Continue reading after malformed lines.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
