package shippingfee

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Input struct {
	Subtotal int64 `json:"subtotal"`
}
type Output struct {
	Fee int64 `json:"fee"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the shipping fee boundaries exercise.
//
// TODO: Calculate shipping from a satang subtotal. Reject negative subtotals; shipping
// is free at and above the threshold.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	fee, err := s.repo.GetFee(input.Subtotal)
	if err != nil {
		return Output{}, err
	}

	return Output{Fee: fee}, nil
}
