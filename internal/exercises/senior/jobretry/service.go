package jobretry

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Jobs        []string `json:"jobs"`
	MaxAttempts int      `json:"max_attempts"`
}
type DeadLetter struct {
	Job       string `json:"job"`
	Attempts  int    `json:"attempts"`
	LastError string `json:"last_error"`
}
type Output struct {
	Acked         []string       `json:"acked"`
	AttemptsByJob map[string]int `json:"attempts_by_job"`
	DeadLetters   []DeadLetter   `json:"dead_letters"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the job retries and dead-letter queue exercise.
//
// TODO: Ack a job only after it succeeds. Retry up to MaxAttempts including the initial
// call. On exhaustion put the job, attempts, and last error into the dead-letter queue.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
