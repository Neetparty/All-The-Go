package httpdrain

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	ShutdownTimeoutMS          int64 `json:"shutdown_timeout_ms"`
	ReleaseAfterShutdownStarts bool  `json:"release_after_shutdown_starts"`
	ProbeNewConnection         bool  `json:"probe_new_connection"`
}
type Output struct {
	RequestStatus         int  `json:"request_status"`
	DeadlineExceeded      bool `json:"deadline_exceeded"`
	NewConnectionRejected bool `json:"new_connection_rejected"`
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
// either case. When ProbeNewConnection is set, wait for the listener to close and
// try a new TCP connection while the original request is still blocked. Do not
// use a reused connection or guess when shutdown started using a sleep.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
