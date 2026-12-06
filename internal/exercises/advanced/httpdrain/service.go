package httpdrain

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	ShutdownTimeoutMS          int64 `json:"shutdown_timeout_ms"`
	ReleaseAfterShutdownStarts bool  `json:"release_after_shutdown_starts"`
}
type Output struct {
	RequestStatus    int  `json:"request_status"`
	DeadlineExceeded bool `json:"deadline_exceeded"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the graceful http shutdown exercise.
//
// TODO: Use channels to wait for /slow to enter before starting shutdown. New
// connections must stop. Let an existing request finish when released, or report a
// shutdown deadline when it stays blocked. Release the test handler during cleanup in
// either case.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
