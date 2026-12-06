package carttotal

import (
	"context"
	"errors"
	"fmt"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Line struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}
type Input struct {
	Lines []Line `json:"lines"`
}
type Output struct {
	Total int64 `json:"total"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the cart total exercise.
//
// TODO: Compute the total in satang from SKUs and quantities. Reject unknown SKUs and
// quantities below one.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	total := 0

	for _, req := range input.Lines {
		price, err := s.repo.CartTotal(req.SKU, int64(req.Quantity))
		if err {
			return Output{}, fmt.Errorf("Error SKU or Quantity not valid")
		}

		total = total + int(price)
	}

	return Output{Total: int64(total)}, nil
}
