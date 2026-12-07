package workerpool

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Jobs    []string `json:"jobs"`
	Workers int      `json:"workers"`
}
type JobResult struct {
	Job    string `json:"job"`
	Status string `json:"status"`
}
type Output struct {
	Results        []JobResult `json:"results"`
	MaxActive      int         `json:"max_active"`
	FastBeforeSlow bool        `json:"fast_before_slow"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the bounded worker pool exercise.
//
// TODO: Run at most the requested number of jobs concurrently and preserve input order
// in results. When both slow and fast jobs are configured, use channels to make the
// fast job finish first. Empty fixture job IDs disable that behavior. Measure active
// workers without timing assumptions. An empty batch returns an empty result list.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
