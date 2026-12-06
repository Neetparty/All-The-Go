package stockreserve

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("exercise not implemented")

type Reservation struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}
type Input struct {
	Requests []Reservation `json:"requests"`
}
type Output struct {
	Succeeded    int            `json:"succeeded"`
	Insufficient int            `json:"insufficient"`
	Stock        map[string]int `json:"stock"`
}

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Run is the entry point for the concurrent stock reservations exercise.
//
// TODO: Launch the listed reservations concurrently. Check and decrement stock
// atomically. Report counts and remaining stock; which worker succeeds is deliberately
// unspecified.
func (s *Service) Run(ctx context.Context, input Input) (Output, error) {
	return Output{}, ErrNotImplemented
}
