package circuitbreak

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Batch struct {
	AtMS      int64 `json:"at_ms"`
	Requests  int   `json:"requests"`
	HoldProbe bool  `json:"hold_probe"`
}
type Input struct {
	Batches []Batch `json:"batches"`
}
type BatchResult struct {
	Succeeded     int `json:"succeeded"`
	Failed        int `json:"failed"`
	Rejected      int `json:"rejected"`
	UpstreamCalls int `json:"upstream_calls"`
}
type Output struct {
	Results []BatchResult `json:"results"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the circuit breaker with a single probe exercise.
//
// TODO: Use the fixture offsets as fake time. After the failure threshold, reject calls
// until the cooldown. Hold the probe upstream response until other callers in that batch
// have attempted entry; only one probe should reach upstream. UpstreamCalls is
// cumulative. A successful call clears the consecutive failure count. A failed
// probe restarts the cooldown from the time of that failure.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
