package stampede

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	PrimaryKey       string `json:"primary_key"`
	OtherKey         string `json:"other_key"`
	Readers          int    `json:"readers"`
	ReadAfterRelease bool   `json:"read_after_release"`
}
type Output struct {
	PrimaryValues               []string `json:"primary_values"`
	PrimaryLoads                int      `json:"primary_loads"`
	OtherValue                  string   `json:"other_value"`
	OtherCompletedBeforeRelease bool     `json:"other_completed_before_release"`
	AfterReleaseValue           string   `json:"after_release_value"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the cache stampede protection exercise.
//
// TODO: Use a barrier to start the requested readers of the primary key and block its
// loader until released. Readers of that key should share one result; the other key
// must finish while the primary loader is still blocked. When requested, read the
// primary key again after the batch finishes and include that read in PrimaryLoads.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
