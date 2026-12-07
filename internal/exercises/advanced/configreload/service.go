package configreload

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Updates []Config `json:"updates"`
	Readers int      `json:"readers"`
}
type Output struct {
	Current       Config `json:"current"`
	Rejected      int    `json:"rejected"`
	ObservedMixed bool   `json:"observed_mixed"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the atomic configuration snapshots exercise.
//
// TODO: Validate that timeout and max attempts are both positive before publishing
// a full config. Run readers during updates and detect any mixed snapshot. A rejected
// update must leave the last accepted version live.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
