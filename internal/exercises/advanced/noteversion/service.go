package noteversion

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Request struct {
	Client        string `json:"client"`
	Method        string `json:"method"`
	ID            string `json:"id"`
	IfMatch       string `json:"if_match"`
	Text          string `json:"text"`
	ParallelGroup string `json:"parallel_group"`
}
type Input struct {
	Requests []Request `json:"requests"`
}
type Response struct {
	Status int    `json:"status"`
	ETag   string `json:"etag"`
	Text   string `json:"text"`
}
type Output struct {
	Responses []Response `json:"responses"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the optimistic concurrency with etags exercise.
//
// TODO: Use quoted ETags for reads and successful writes. Check If-Match and update the
// version atomically; a stale writer receives 412. Record the ETag and text for
// successful responses. Execute runs of requests with the same nonempty ParallelGroup
// concurrently, starting them at a barrier. Record their results in status-code order
// before processing the next request; the fixture does not assume which writer wins.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
