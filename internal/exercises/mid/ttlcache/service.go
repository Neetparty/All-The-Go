package ttlcache

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Read struct {
	Key  string `json:"key"`
	AtMS int64  `json:"at_ms"`
}
type Input struct {
	TTLMS int64  `json:"ttl_ms"`
	Reads []Read `json:"reads"`
}
type Output struct {
	Values      []string `json:"values"`
	LoaderCalls int      `json:"loader_calls"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the ttl cache exercise.
//
// TODO: Drive reads with the listed fake-clock offsets. Reuse values before expiry; at
// the exact TTL boundary reload from the scripted loader.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
