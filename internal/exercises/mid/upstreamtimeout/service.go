package upstreamtimeout

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	TimeoutMS int64 `json:"timeout_ms"`
}
type Output struct {
	Status           int    `json:"status"`
	Name             string `json:"name"`
	UpstreamCanceled bool   `json:"upstream_canceled"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the upstream deadline and cancellation exercise.
//
// TODO: Call a local httptest upstream with a request deadline. Decode a successful
// response, map a non-2xx upstream response to 502, and map an expired deadline to 504.
// In the blocking fixture, the upstream should wait on its request context and report
// that cancellation was observed.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
