package orderstates

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Event string `json:"event"`
}
type Output struct {
	Status   string `json:"status"`
	Conflict bool   `json:"conflict"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the order state machine exercise.
//
// TODO: Move pending to paid on pay and paid to shipped on ship. Allow cancellation only
// from pending or paid. Map forbidden transitions to a conflict and leave the original
// status unchanged.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
